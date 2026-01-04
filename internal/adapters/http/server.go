package httpadapter

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/okayjosh/schedular/internal/application/auth"
	"github.com/okayjosh/schedular/internal/application/connector"
	executionapp "github.com/okayjosh/schedular/internal/application/execution"
	scheduleapp "github.com/okayjosh/schedular/internal/application/schedule"
	domainschedule "github.com/okayjosh/schedular/internal/domain/schedule"
	"github.com/okayjosh/schedular/internal/ports"
)

const defaultPage = 1

// Server hosts the Gin router and application services.
type Server struct {
	router           *gin.Engine
	connectorService *connector.Service
	scheduleService  *scheduleapp.ScheduleService
	executionService *executionapp.ExecutionService
	connectionRepo   ports.ConnectionRepository
	authService      *auth.AuthService
	swaggerSpec      []byte
}

// NewServer builds a server that exposes every route from the OpenAPI spec plus a swagger endpoint.
func NewServer(
	connectorService *connector.Service,
	scheduleService *scheduleapp.ScheduleService,
	executionService *executionapp.ExecutionService,
	connectionRepo ports.ConnectionRepository,
	authService *auth.AuthService,
	swaggerPath string,
) *Server {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	server := &Server{
		router:           router,
		connectorService: connectorService,
		scheduleService:  scheduleService,
		executionService: executionService,
		connectionRepo:   connectionRepo,
		authService:      authService,
		swaggerSpec:      loadSwaggerSpec(swaggerPath),
	}
	server.registerRoutes()
	return server
}

func loadSwaggerSpec(path string) []byte {
	if path == "" {
		return nil
	}
	spec, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("warning: failed to load swagger spec: %v\n", err)
		return nil
	}
	return spec
}

// Router returns the underlying Gin handler.
func (s *Server) Router() http.Handler {
	return s.router
}

func (s *Server) registerRoutes() {
	s.router.GET("/providers", s.listProviders)
	s.router.GET("/me", s.currentUser)

	authGroup := s.router.Group("/auth")
	authGroup.GET("/google/start", s.googleStart)
	authGroup.POST("/google/callback", s.googleCallback)

	connections := s.router.Group("/connections")
	connections.GET("", s.listConnections)
	connections.POST("", s.createConnection)
	connections.GET("/:connection_id", s.getConnection)
	connections.DELETE("/:connection_id", s.deleteConnection)

	schedules := s.router.Group("/schedules")
	schedules.GET("", s.listSchedules)
	schedules.POST("", s.createSchedule)
	schedules.GET("/:schedule_id", s.getSchedule)
	schedules.PATCH("/:schedule_id", s.patchSchedule)
	schedules.DELETE("/:schedule_id", s.archiveSchedule)
	schedules.POST("/:schedule_id/pause", s.pauseSchedule)
	schedules.POST("/:schedule_id/resume", s.resumeSchedule)
	schedules.GET("/:schedule_id/executions", s.listScheduleExecutions)

	executions := s.router.Group("/executions")
	executions.GET("/:execution_id", s.getExecution)
	executions.POST("/:execution_id/retry", s.retryExecution)

	s.router.POST("/templates/love-message", s.generateLoveMessage)
	s.router.POST("/news/digest/preview", s.previewNewsDigest)
	s.router.POST("/webhooks/providers/:provider_key", s.handleProviderWebhook)
	s.router.GET("/docs/swagger", s.serveSwaggerSpec)
}

func (s *Server) listProviders(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": s.connectorService.Providers()})
}

func (s *Server) currentUser(c *gin.Context) {
	c.JSON(http.StatusOK, s.authService.Profile())
}

func (s *Server) googleStart(c *gin.Context) {
	state := c.Query("state")
	authURL := fmt.Sprintf("https://accounts.google.com/o/oauth2/auth?state=%s", state)
	c.JSON(http.StatusOK, gin.H{"auth_url": authURL, "state": state})
}

type googleCallbackRequest struct {
	Code        string `json:"code" binding:"required"`
	RedirectURI string `json:"redirect_uri" binding:"required"`
	State       string `json:"state"`
}

func (s *Server) googleCallback(c *gin.Context) {
	var payload googleCallbackRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s.authService.TokenResponse())
}

func (s *Server) listConnections(c *gin.Context) {
	items, err := s.connectionRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (s *Server) createConnection(c *gin.Context) {
	var payload connector.CreateConnectionRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	conn, err := s.connectorService.CreateConnection(payload)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, conn)
}

func (s *Server) getConnection(c *gin.Context) {
	id := c.Param("connection_id")
	conn, found, err := s.connectionRepo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "connection not found"})
		return
	}
	c.JSON(http.StatusOK, conn)
}

func (s *Server) deleteConnection(c *gin.Context) {
	id := c.Param("connection_id")
	if _, found, err := s.connectionRepo.FindByID(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	} else if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "connection not found"})
		return
	}
	if err := s.connectionRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) listSchedules(c *gin.Context) {
	lists, err := s.scheduleService.ListSchedules()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	statusFilter := c.Query("status")
	typeFilter := c.Query("type")
	filtered := filterSchedules(lists, statusFilter, typeFilter)
	c.JSON(http.StatusOK, gin.H{
		"items":    filtered,
		"page":     defaultPage,
		"per_page": len(filtered),
		"total":    len(filtered),
	})
}

func filterSchedules(list []domainschedule.Schedule, status, kind string) []domainschedule.Schedule {
	result := make([]domainschedule.Schedule, 0, len(list))
	for _, sched := range list {
		if status != "" && string(sched.Status) != status {
			continue
		}
		if kind != "" && string(sched.Type) != kind {
			continue
		}
		result = append(result, sched)
	}
	return result
}

func (s *Server) createSchedule(c *gin.Context) {
	var payload scheduleapp.CreateScheduleRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	sched, err := s.scheduleService.CreateSchedule(payload)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if _, err := s.executionService.CreateForSchedule(sched); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, sched)
}

func (s *Server) getSchedule(c *gin.Context) {
	id := c.Param("schedule_id")
	sched, found, err := s.scheduleService.GetSchedule(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "schedule not found"})
		return
	}
	c.JSON(http.StatusOK, sched)
}

func (s *Server) patchSchedule(c *gin.Context) {
	id := c.Param("schedule_id")
	var payload scheduleapp.SchedulePatchRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, err := s.scheduleService.UpdateSchedule(id, payload)
	if err != nil {
		if errors.Is(err, scheduleapp.ErrScheduleNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "schedule not found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, updated)
}

func (s *Server) archiveSchedule(c *gin.Context) {
	s.updateScheduleStatus(c, domainschedule.StatusArchived)
}

func (s *Server) pauseSchedule(c *gin.Context) {
	s.updateScheduleStatus(c, domainschedule.StatusPaused)
}

func (s *Server) resumeSchedule(c *gin.Context) {
	s.updateScheduleStatus(c, domainschedule.StatusActive)
}

func (s *Server) updateScheduleStatus(c *gin.Context, status domainschedule.Status) {
	id := c.Param("schedule_id")
	sched, err := s.scheduleService.SetStatus(id, status)
	if err != nil {
		if errors.Is(err, scheduleapp.ErrScheduleNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "schedule not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, sched)
}

func (s *Server) listScheduleExecutions(c *gin.Context) {
	id := c.Param("schedule_id")
	executions, err := s.executionService.ListForSchedule(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": executions, "page": defaultPage, "per_page": len(executions), "total": len(executions)})
}

func (s *Server) getExecution(c *gin.Context) {
	id := c.Param("execution_id")
	exec, found, err := s.executionService.GetExecution(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "execution not found"})
		return
	}
	c.JSON(http.StatusOK, exec)
}

func (s *Server) retryExecution(c *gin.Context) {
	id := c.Param("execution_id")
	exec, err := s.executionService.RetryExecution(id)
	if err != nil {
		if errors.Is(err, executionapp.ErrExecutionNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "execution not found"})
			return
		}
		if errors.Is(err, executionapp.ErrCannotRetryExecution) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, exec)
}

type loveMessageRequest struct {
	PartnerName *string `json:"partner_name"`
	Tone        string  `json:"tone"`
	Language    string  `json:"language"`
	MemoryKey   *string `json:"memory_key"`
}

func (s *Server) generateLoveMessage(c *gin.Context) {
	var payload loveMessageRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	recipient := "beloved"
	if payload.PartnerName != nil && *payload.PartnerName != "" {
		recipient = *payload.PartnerName
	}
	tone := strings.ToLower(payload.Tone)
	if tone == "" {
		tone = "romantic"
	}
	message := fmt.Sprintf("Hey %s, here is a %s love note delivered via %s.", recipient, tone, strings.ToUpper(payload.Language))
	c.JSON(http.StatusOK, gin.H{"message": message})
}

type newsDigestPreviewRequest struct {
	Categories []string `json:"categories"`
	MaxItems   int      `json:"max_items"`
}

func (s *Server) previewNewsDigest(c *gin.Context) {
	var payload newsDigestPreviewRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if payload.MaxItems <= 0 {
		payload.MaxItems = 3
	}
	country := "NG"
	now := time.Now().UTC()
	items := make([]map[string]any, 0, payload.MaxItems)
	baseTitles := []string{"Market Pulse", "Tech Tracker", "Security Brief", "Energy Watch"}
	for i := 0; i < payload.MaxItems; i++ {
		title := baseTitles[i%len(baseTitles)]
		category := "general"
		if len(payload.Categories) > 0 {
			category = strings.ToUpper(payload.Categories[i%len(payload.Categories)])
		}
		items = append(items, map[string]any{
			"title":        fmt.Sprintf("%s %d", title, i+1),
			"summary":      fmt.Sprintf("%s insights for %s", title, category),
			"source":       "NOSS Digest",
			"url":          fmt.Sprintf("https://noss.ng/digest/%d", i+1),
			"published_at": now.Add(-time.Duration(i) * time.Hour).Format(time.RFC3339),
		})
	}
	c.JSON(http.StatusOK, gin.H{"generated_at": now.Format(time.RFC3339), "country": country, "items": items})
}

func (s *Server) handleProviderWebhook(c *gin.Context) {
	c.Status(http.StatusOK)
}

func (s *Server) serveSwaggerSpec(c *gin.Context) {
	if len(s.swaggerSpec) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "swagger spec unavailable"})
		return
	}
	c.Data(http.StatusOK, "application/yaml; charset=utf-8", s.swaggerSpec)
}

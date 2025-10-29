package views

import (
	"log/slog"
	"net/http"

	"cloud.google.com/go/pubsub"
	"github.com/gin-gonic/gin"

	"github.com/thoughtgears/emulator-ui/services"
)

type PageData struct {
	Topics        []string
	Subscriptions []*pubsub.SubscriptionConfig
	TopicError    string
	SubError      string
}

type DashboardHandler struct {
	service *services.PubSubService
	logger  *slog.Logger
}

func NewDashboardHandler(service *services.PubSubService, logger *slog.Logger) *DashboardHandler {
	return &DashboardHandler{
		service: service,
		logger:  logger,
	}
}

func (h *DashboardHandler) RegisterRoutes(router *gin.Engine) {
	router.GET("/", h.showDashboard)
	router.POST("/topics/create", h.createTopic)
	router.POST("/topics/delete", h.deleteTopic)
	router.POST("/subscriptions/create", h.createSubscription)
	router.POST("/subscriptions/delete", h.deleteSubscription)
}

func (h *DashboardHandler) showDashboard(c *gin.Context) {
	pageData := PageData{}
	var pageErr error

	pageData.Topics, pageErr = h.service.ListTopics(c.Request.Context())
	if pageErr != nil {
		h.logger.Error("Failed to list topics", "error", pageErr)
		pageData.TopicError = "Could not list topics"
	}

	pageData.Subscriptions, pageErr = h.service.ListSubscriptions(c.Request.Context())
	if pageErr != nil {
		h.logger.Error("Failed to list subscriptions", "error", pageErr)
		pageData.SubError = "Could not list subscriptions"
	}

	c.HTML(http.StatusOK, "index.gohtml", pageData)
}

func (h *DashboardHandler) createTopic(c *gin.Context) {
	topicID := c.PostForm("topicId")
	if topicID == "" {
		// In a real app, you might use flash messages to show errors.
		// For simplicity, we just redirect.
		c.Redirect(http.StatusFound, "/")
		return
	}

	if err := h.service.CreateTopic(c.Request.Context(), topicID); err != nil {
		h.logger.Error("Failed to create topic", "error", err)
	}

	c.Redirect(http.StatusFound, "/")
}

func (h *DashboardHandler) deleteTopic(c *gin.Context) {
	topicID := c.PostForm("topicId")
	if err := h.service.DeleteTopic(c.Request.Context(), topicID); err != nil {
		h.logger.Error("Failed to delete topic", "error", err, "topicId", topicID)
	}
	c.Redirect(http.StatusFound, "/")
}

func (h *DashboardHandler) createSubscription(c *gin.Context) {
	subID := c.PostForm("subId")
	topicID := c.PostForm("topicId")
	if subID == "" || topicID == "" {
		c.Redirect(http.StatusFound, "/")
		return
	}
	if err := h.service.CreateSubscription(c.Request.Context(), subID, topicID); err != nil {
		h.logger.Error("Failed to create subscription", "error", err)
	}
	c.Redirect(http.StatusFound, "/")
}

func (h *DashboardHandler) deleteSubscription(c *gin.Context) {
	subID := c.PostForm("subId")
	if err := h.service.DeleteSubscription(c.Request.Context(), subID); err != nil {
		h.logger.Error("Failed to delete subscription", "error", err, "subId", subID)
	}
	c.Redirect(http.StatusFound, "/")
}

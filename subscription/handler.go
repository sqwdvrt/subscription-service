package subscription

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"proj2/pkg/logger"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

//
// ─── CREATE ─────────────────────────────────────────────────────────────────────
//

// CreateSubscription godoc
// @Summary Create a subscription
// @Description Creates a new user subscription
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body SubscriptionInput true "Subscription data"
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /subscriptions [post]
func (h *Handler) Create(c echo.Context) error {
	var input SubscriptionInput

	logger.Log.Info().Msg("Create request received")

	if err := c.Bind(&input); err != nil {
		logger.Log.Error().Err(err).Msg("invalid JSON in Create")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
	}

	id, err := h.service.Create(c.Request().Context(), input)
	if err != nil {
		logger.Log.Error().Err(err).Msg("service.Create failed")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, map[string]string{"id": id})
}

//
// ─── GET ────────────────────────────────────────────────────────────────────────
//

// GetSubscription godoc
// @Summary Get subscription by ID
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} Subscription
// @Failure 404 {object} map[string]string
// @Router /subscriptions/{id} [get]

func (h *Handler) Get(c echo.Context) error {
	id := c.Param("id")

	logger.Log.Info().Str("id", id).Msg("Get request received")

	sub, err := h.service.Get(c.Request().Context(), id)
	if err != nil {
		logger.Log.Error().Err(err).Str("id", id).Msg("Get failed")
		return c.JSON(http.StatusNotFound, map[string]string{"error": "subscription not found"})
	}

	return c.JSON(http.StatusOK, sub)
}

//
// ─── LIST ───────────────────────────────────────────────────────────────────────
//

func (h *Handler) List(c echo.Context) error {
	logger.Log.Info().Msg("List request received")

	subs, err := h.service.List(c.Request().Context())
	if err != nil {
		logger.Log.Error().Err(err).Msg("List failed")
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, subs)
}

//
// ─── UPDATE ─────────────────────────────────────────────────────────────────────
//

func (h *Handler) Update(c echo.Context) error {
	id := c.Param("id")
	var input SubscriptionInput

	logger.Log.Info().Str("id", id).Msg("Update request received")

	if err := c.Bind(&input); err != nil {
		logger.Log.Error().Err(err).Msg("invalid JSON in Update")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
	}

	if err := h.service.Update(c.Request().Context(), id, input); err != nil {
		logger.Log.Error().Err(err).Str("id", id).Msg("Update failed")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.NoContent(http.StatusOK)
}

//
// ─── DELETE ─────────────────────────────────────────────────────────────────────
//

func (h *Handler) Delete(c echo.Context) error {
	id := c.Param("id")

	logger.Log.Info().Str("id", id).Msg("Delete request received")

	if err := h.service.Delete(c.Request().Context(), id); err != nil {
		logger.Log.Error().Err(err).Str("id", id).Msg("Delete failed")
		return c.JSON(http.StatusNotFound, map[string]string{"error": "subscription not found"})
	}

	return c.NoContent(http.StatusOK)
}

//
// ─── SUMMARY ────────────────────────────────────────────────────────────────────
//

// Summary godoc
// @Summary Calculate total subscription cost
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "User ID"
// @Param service_name query string false "Service Name"
// @Param from query string true "Start period (MM-YYYY)"
// @Param to query string true "End period (MM-YYYY)"
// @Success 200 {object} map[string]int
// @Failure 400 {object} map[string]string
// @Router /subscriptions/summary [get]
func (h *Handler) Summary(c echo.Context) error {
	userID := c.QueryParam("user_id")
	serviceName := c.QueryParam("service_name")
	from := c.QueryParam("from")
	to := c.QueryParam("to")

	logger.Log.Info().
		Str("user_id", userID).
		Str("service_name", serviceName).
		Str("from", from).
		Str("to", to).
		Msg("Summary request received")

	if from == "" || to == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "query params 'from' and 'to' are required (format MM-YYYY)",
		})
	}

	total, err := h.service.Summary(c.Request().Context(), userID, serviceName, from, to)
	if err != nil {
		logger.Log.Error().Err(err).Msg("Summary failed")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]int{"total": total})
}

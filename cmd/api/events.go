package main

import (
	"fmt"
	"net/http"
	"rest-api-events/internal/database"
	"strconv"

	"github.com/gin-gonic/gin"
)

// @Summary Crea un nuevo evento
// @Description Crea un nuevo evento en la base de datos para el usuario autenticado.
// @Tags events
// @Accept json
// @Produce json
// @Param event body database.Event true "Datos del evento a crear"
// @Success 201 {object} database.Event
// @Failure 400 {object} gin.H "Solicitud inválida (ej. error de validación JSON)"
// @Failure 500 {object} gin.H "Error interno del servidor al insertar el evento"
// @Router /api/v1/events [post]
func (app *application) createEvent(c *gin.Context) {
	var event database.Event

	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	user := app.GetUserFromContext(c)
	event.OwnerId = user.Id

	err := app.models.Events.Insert(&event)

	if err != nil {
		fmt.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create event"})
		return
	}

	c.JSON(http.StatusCreated, event)
}

// getEvents return all events
//
// @Summary Return all events
// @Description Returns all events
// @Tags events
// @Accept json
// @Produce json
// @Success 200 {object} []database.Event
// @Router /api/v1/events [get]
func (app *application) getAllEvents(c *gin.Context) {
	events, err := app.models.Events.GetAll()

	if err != nil {
		fmt.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get all events"})
	}

	c.JSON(http.StatusOK, events)
}

// @Summary      Obtiene los detalles de un evento
// @Description  Busca y devuelve los detalles de un evento por su ID.
// @Tags         events
// @Produce      json
// @Param        id   path   int  true  "ID del Evento"
// @Success      200  {object}  database.Event
// @Failure      400  {object}  gin.H "ID de evento inválido (no es un número)"
// @Failure      404  {object}  gin.H "Evento no encontrado"
// @Failure      500  {object}  gin.H "Error interno del servidor al recuperar el evento"
// @Router       /api/v1/events/{id} [get]
func (app *application) getEvent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event id"})
	}

	event, err := app.models.Events.Get(id)

	if event == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve event"})
	}

	c.JSON(http.StatusOK, event)
}

// @Summary      Actualiza un evento existente
// @Description  Actualiza un evento existente por su ID. Solo el propietario del evento puede realizar esta acción.
// @Tags         events
// @Accept       json
// @Produce      json
// @Param        id   path   int  true  "ID del Evento a actualizar"
// @Param        event body database.Event true "Datos actualizados del evento"
// @Success      200 {object} database.Event
// @Failure      400 {object} gin.H "ID de evento inválido o solicitud JSON inválida"
// @Failure      403 {object} gin.H "No tiene permisos para editar este evento"
// @Failure      404 {object} gin.H "Evento no encontrado"
// @Failure      500 {object} gin.H "Error interno del servidor al recuperar o actualizar el evento"
// @Router       /api/v1/events/{id} [put]
func (app *application) updateEvent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event id"})
		return
	}

	user := app.GetUserFromContext(c)
	existingEvent, err := app.models.Events.Get(id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve event"})
		return
	}

	if existingEvent == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
	}

	if existingEvent.OwnerId != user.Id {
		c.JSON(http.StatusForbidden, gin.H{"error": "You do not have permission to edit this event"})
		return
	}

	updatedEvent := &database.Event{}

	if err := c.ShouldBindJSON(updatedEvent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedEvent.Id = id

	if err := app.models.Events.Update(updatedEvent); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update event"})
		return
	}

	c.JSON(http.StatusOK, updatedEvent)
}

// @Summary      Elimina un evento
// @Description  Elimina un evento existente por su ID. Solo el propietario del evento puede realizar esta acción.
// @Tags         events
// @Produce      json
// @Param        id   path   int  true  "ID del Evento a eliminar"
// @Success      204 "Operación exitosa, no hay contenido para devolver"
// @Failure      400 {object} gin.H "ID de evento inválido (no es un número)"
// @Failure      403 {object} gin.H "No tiene permisos para eliminar este evento"
// @Failure      404 {object} gin.H "Evento no encontrado"
// @Failure      500 {object} gin.H "Error interno del servidor al recuperar o eliminar el evento"
// @Router       /api/v1/events/{id} [delete]
func (app *application) deleteEvent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event id"})
	}

	user := app.GetUserFromContext(c)
	existingEvent, err := app.models.Events.Get(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve event"})
		return
	}

	if existingEvent == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	if existingEvent.OwnerId != user.Id {
		c.JSON(http.StatusForbidden, gin.H{"error": "You do not have permission to delete this event"})
		return
	}

	if err := app.models.Events.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete event"})
	}

	c.JSON(http.StatusNoContent, nil)
}

// @Summary      Añade un asistente a un evento
// @Description  Registra un usuario específico como asistente a un evento. Solo el propietario del evento puede realizar esta acción.
// @Tags         attendees, events
// @Accept       json
// @Produce      json
// @Param        id   path   int  true  "ID del Evento"
// @Param        userId   path   int  true  "ID del Usuario a añadir como asistente"
// @Success      201  {object}  database.Attendee
// @Failure      400  {object}  gin.H "ID de evento o ID de usuario inválidos"
// @Failure      403  {object}  gin.H "No tiene permisos para añadir asistentes a este evento"
// @Failure      404  {object}  gin.H "Evento o Usuario no encontrado"
// @Failure      409  {object}  gin.H "El usuario ya es un asistente de este evento"
// @Failure      500  {object}  gin.H "Error interno del servidor al verificar o crear el asistente"
// @Router       /api/v1/events/{id}/attendees/{userId} [post]
func (app *application) addAttendeeToEvent(c *gin.Context) {
	eventId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event id"})
	}

	userId, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user id"})
	}

	event, err := app.models.Events.Get(eventId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve event"})
	}
	if event == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
	}

	userToAdd, err := app.models.Users.Get(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user"})
	}
	if userToAdd == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
	}

	user := app.GetUserFromContext(c)

	if event.OwnerId != user.Id {
		c.JSON(http.StatusForbidden, gin.H{"error": "You do not have permission to add an attendee"})
		return
	}

	existingAttendee, err := app.models.Attendees.GetByEventAndAttendee(event.Id, userToAdd.Id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve attendee"})
	}
	if existingAttendee != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Attendee already exists"})
		return
	}

	attendee := database.Attendee{
		EventId: event.Id,
		UserId:  userToAdd.Id,
	}

	_, err = app.models.Attendees.Insert(&attendee)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert attendee"})
	}

	c.JSON(http.StatusCreated, attendee)
}

// @Summary      Obtiene la lista de asistentes de un evento
// @Description  Devuelve una lista de todos los usuarios registrados como asistentes para un evento específico.
// @Tags         attendees, events
// @Produce      json
// @Param        id   path   int  true  "ID del Evento"
// @Success      200  {array}  database.User "La respuesta es un array de objetos de usuario (attendees)"
// @Failure      400  {object}  gin.H "ID de evento inválido (no es un número)"
// @Failure      500  {object}  gin.H "Error interno del servidor al recuperar la lista de asistentes"
// @Router       /api/v1/events/{id}/attendees [get]
func (app *application) getAttendeesForEvent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event id"})
		return
	}

	users, err := app.models.Attendees.GetAttendeesByEvent(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve attendees for event"})
		return
	}

	c.JSON(http.StatusOK, users)
}

// @Summary      Elimina un asistente de un evento
// @Description  Elimina el registro de asistencia de un usuario específico de un evento. Solo el propietario del evento puede realizar esta acción.
// @Tags         attendees, events
// @Produce      json
// @Param        id   path   int  true  "ID del Evento"
// @Param        userId   path   int  true  "ID del Usuario a eliminar como asistente"
// @Success      204 "Operación exitosa, el asistente ha sido eliminado"
// @Failure      400  {object}  gin.H "ID de evento o ID de usuario inválidos"
// @Failure      403  {object}  gin.H "No tiene permisos para eliminar asistentes de este evento"
// @Failure      404  {object}  gin.H "Evento no encontrado"
// @Failure      500  {object}  gin.H "Error interno del servidor al verificar o eliminar el asistente"
// @Router       /api/v1/events/{id}/attendees/{userId} [delete]
func (app *application) deleteAttendeeFromEvent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event id"})
		return
	}

	userId, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user id"})
		return
	}

	event, err := app.models.Events.Get(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve event"})
		return
	}
	if event == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	user := app.GetUserFromContext(c)
	if event.OwnerId != user.Id {
		c.JSON(http.StatusForbidden, gin.H{"error": "You do not have permission to delete attendees on this event"})
		return
	}

	err = app.models.Attendees.Delete(userId, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete attendee"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// @Summary      Obtiene los eventos a los que asiste un usuario
// @Description  Devuelve una lista de todos los eventos a los que un usuario específico está registrado como asistente, usando su ID de usuario.
// @Tags         attendees, events
// @Produce      json
// @Param        id   path   int  true  "ID del Usuario (Attendee)"
// @Success      200  {array}  database.Event "La respuesta es un array de objetos de evento"
// @Failure      400  {object}  gin.H "ID de asistente inválido (no es un número)"
// @Failure      500  {object}  gin.H "Error interno del servidor al recuperar la lista de eventos"
// @Router       /api/v1/attendees/{id}/events [get]
func (app *application) getEventsByAttendee(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid attendee id"})
		return
	}

	events, err := app.models.Attendees.GetEventsByAttendee(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve events by attendee"})
		return
	}

	c.JSON(http.StatusOK, events)
}

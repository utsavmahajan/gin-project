package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/utsavmahajan/gin-project/internal/database"
)

func (app *application) createEvent(c *gin.Context){
	var event database.Event
	if err := c.ShouldBindJSON(&event); err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error": err.Error()})
		return
	}
	user := app.GetUserFromContext(c)
	event.Owner_id = user.Id
	if err := app.models.Events.Insert(&event); err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"Failed To create Event"})
		return
	}
	c.JSON(http.StatusCreated,event)
}

func (app *application) getEvent(c *gin.Context){
	id , err := strconv.Atoi(c.Param("id"))
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":"Inavlid Event ID"})
		return
	}
	event , err := app.models.Events.Get(id)

	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"Failed To Retrive Event"})
		return
	}
	if event == nil{
		c.JSON(http.StatusNotFound,gin.H{"error":"Event Not Found"})
		return
	}
	c.JSON(http.StatusOK,event)
}

func (app * application) getAllEvents(c *gin.Context){
	events, err := app.models.Events.GetAll()

	if err != nil {
		c.JSON(http.StatusInternalServerError,gin.H{"error": "Failed to retrive events"})
		return
	}
	c.JSON(http.StatusOK,events)
}

func (app *application) updateEvent(c *gin.Context){
	id , err := strconv.Atoi(c.Param("id"))
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":"Inavlid Event ID"})
		return
	}
	user := app.GetUserFromContext(c)
	existingEvent, err := app.models.Events.Get(id)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"Failed To Retrive Event"})
		return
	}
	if existingEvent == nil{
		c.JSON(http.StatusNotFound,gin.H{"error":"Event Not Found"})
		return
	}
	if existingEvent.Owner_id != user.Id{
		c.JSON(http.StatusForbidden,gin.H{"error":"User is Not Authorized"})
		return
	}
	updatedEvent := &database.Event{}
	if err := c.ShouldBindJSON(updatedEvent); err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
		return
	}
	updatedEvent.Id = id

	if err := app.models.Events.Update(updatedEvent); err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"Failed to update event"})
		return
	}
	c.JSON(http.StatusOK,updatedEvent)
}

func (app *application) deleteEvent(c *gin.Context){
	id , err := strconv.Atoi(c.Param("id"))
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":"Inavlid ID"})
		return
	}
	user := app.GetUserFromContext(c)
	existingEvent,err := app.models.Events.Get(id)
	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error":"Failed To Retrive Event"})
		return
	}
	if existingEvent == nil{
		c.JSON(http.StatusNotFound, gin.H{"error":"Event Not Found"})
		return
	}
	if existingEvent.Owner_id != user.Id{
		c.JSON(http.StatusForbidden,gin.H{"error":"User is Not Authorized"})
		return
	}
	if err := app.models.Events.Delete(id); err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error":"Failed To Delet Event"})
		return
	}
	c.JSON(http.StatusOK,nil)
}

func (app *application) addAttendeeToEvent(c *gin.Context){
	eventId , err := strconv.Atoi(c.Param("id"))
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":"Invalid event id"})
		return
	}

	userId, err := strconv.Atoi(c.Param("userId"))
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":"Inavlid User ID"})
		return
	}

	event, err := app.models.Events.Get(eventId)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"Failed to retrive event"})
		return
	}
	if event == nil{
		c.JSON(http.StatusNotFound,gin.H{"error":"Event Not Found"})
		return
	}
	userToAdd , err := app.models.Users.Get(userId)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"Failed to retrive event"})
		return
	}
	if userToAdd == nil{
		c.JSON(http.StatusNotFound,gin.H{"error":"User Not Found"})
		return
	}

	user := app.GetUserFromContext(c)
	if event.Owner_id != user.Id{
		c.JSON(http.StatusForbidden,gin.H{"error":"User is Not Authorized"})
		return
	}

	existingAttendee , err := app.models.Attendees.GetByEventAndAttendee(event.Id,userToAdd.Id)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"Failed to retrive Attendee"})
		return
	}
	if existingAttendee != nil{
		c.JSON(http.StatusConflict,gin.H{"error":"Attendee already exists"})
	}

	attendee := database.Attendees{
		EventId: event.Id,
		UserId: userToAdd.Id,
	}
	_, err = app.models.Attendees.Insert(&attendee)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"Failed to add Attendee"})
		return
	}
	c.JSON(http.StatusCreated,attendee)
}

func (app *application) getAttendeesForEvent(c *gin.Context){
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":"Invalid event id"})
		return
	}
	users, err := app.models.Attendees.GetAttendeesByEvent(id)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"Failed to retrive Attendee for event"})
		return
	}
	c.JSON(http.StatusOK,users)
}


func (app *application) deleteAttendeeFromEvent(c *gin.Context){
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":"Invalid event id"})
		return
	}
	userId, err := strconv.Atoi(c.Param("userId"))
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":"Invalid User id"})
		return
	}
	event , err := app.models.Events.Get(id)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"Something went Wrong"})
		return
	}
	if event == nil{
		c.JSON(http.StatusNotFound,gin.H{"error":"Event Not Found"})
		return
	}
	user := app.GetUserFromContext(c)
	if event.Owner_id != user.Id{
		c.JSON(http.StatusForbidden,gin.H{"error":"User is Not Authorized"})
		return
	}
	err = app.models.Attendees.Delete(userId,id)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"Failed to delete Attendee"})
		return
	}
	c.JSON(http.StatusNoContent,nil)
}

func (app *application) getEventsByAttendee(c *gin.Context){
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":"Invalid attendee id"})
		return
	}
	events,err := app.models.Attendees.GetEventsByAttendee(id)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":"Failed to Get Events"})
		return
	}
	c.JSON(http.StatusOK,events)
}
package routes

import (
	"net/http"
	"strconv"
	"github.com/Rishu-89/go-backend-rest-api-sql-project/models"
	"github.com/gin-gonic/gin"
)


func getEvents(context *gin.Context){
	events,err:=models.GetAllEvents()
	if err!=nil{
		context.JSON(http.StatusInternalServerError,gin.H{"message":"could not fetch events. Try again later"})
		return
	}
	context.JSON(http.StatusOK,events)
}

func getEvent(context *gin.Context){
	eventId,err:=strconv.ParseInt(context.Param("id"),10,64)
	if err!=nil{
		context.JSON(http.StatusBadRequest,gin.H{"message":"could not parse event id."})
	}
	event,err:=models.GetEventByID(eventId)
	if err!=nil{
		context.JSON(http.StatusInternalServerError,gin.H{"message":"could not fetch event."})
		return 
	}
	context.JSON(http.StatusOK,event)
}


func createEvent(context *gin.Context){
	

	var event models.Event
	err:=context.ShouldBindJSON(&event)

	if err!=nil{
		context.JSON(http.StatusBadRequest,gin.H{
			"message":"could not prase request data.",
		})
		return
	}


	uId:=context.GetInt64("uId")
	event.UserId=uId

	err=event.Save()
	if err!=nil{
		context.JSON(http.StatusInternalServerError,gin.H{"message":"could not create events. Try again later"})
		return
	}
	context.JSON(http.StatusCreated,gin.H{
		"message":"Event created",
		"event":event,
	})
}




func updateEvent(context *gin.Context){
	eventId,err:=strconv.ParseInt(context.Param("id"),10,64)
	if err!=nil{
		context.JSON(http.StatusInternalServerError,gin.H{"message":"could not fetch events. Try again later"})
		return
	}
	event,err:=models.GetEventByID(eventId)
	if err!=nil{
		context.JSON(http.StatusInternalServerError,gin.H{"message":"could not fetch event."})
		return 
	}
	uId:=context.GetInt64("uId")
	
	if event.UserId!=uId{
		context.JSON(http.StatusUnauthorized,gin.H{"message":"Not authorized to update Event"})
		return
	}

	var updatedEvent models.Event
	err=context.ShouldBindJSON(&updatedEvent)
	if err!=nil{
		context.JSON(http.StatusBadRequest,gin.H{
			"message":"could not prase request data.",
		})
		return
	}
	updatedEvent.ID=eventId
	err=updatedEvent.Update()
	if err!=nil{
		context.JSON(http.StatusInternalServerError,gin.H{
			"message":"could not update event.",
		})
		return
	}
	context.JSON(http.StatusOK,gin.H{
		"message":"Event update sucessfulluy.",
	})
}

func deleteEvent(context *gin.Context){
	eventId,err:=strconv.ParseInt(context.Param("id"),10,64)
	if err!=nil{
		context.JSON(http.StatusInternalServerError,gin.H{"message":"could not fetch events. Try again later"})
		return
	}
	event,err:=models.GetEventByID(eventId)
	if err!=nil{
		context.JSON(http.StatusInternalServerError,gin.H{"message":"could not fetch event."})
		return 
	}

	uId:=context.GetInt64("uId")
	
	if event.UserId!=uId{
		context.JSON(http.StatusUnauthorized,gin.H{"message":"Not authorized to Delete Event"})
		return
	}

	event.ID=eventId;
	err=event.Delete()
	if err!=nil{
		context.JSON(http.StatusInternalServerError,gin.H{
			"message":"could not delete event.",
		})
		return
	}
	context.JSON(http.StatusOK,gin.H{
		"message":"event deleted sucessfully",
	})
}
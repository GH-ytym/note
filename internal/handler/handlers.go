package handler

// Package handler keeps compatibility constructors while feature HTTP adapters live with their domain packages.
import (
	authdomain "note/internal/auth"
	authhandler "note/internal/auth/handler"
	"note/internal/calendar"
	"note/internal/event"
	groupdomain "note/internal/group"
	grouphandler "note/internal/group/handler"
	notificationdomain "note/internal/notification"
	notificationhandler "note/internal/notification/handler"
	"note/internal/profile"
	"note/internal/todo"
)

type LoginResponse = authhandler.LoginResponse
type RegisterResponse = authhandler.RegisterResponse
type AuthHandler = authhandler.AuthHandler
type CalendarHandler = calendar.CalendarHandler
type EventDetailResponse = event.EventDetailResponse
type EventHandler = event.EventHandler
type GroupMemberResponse = groupdomain.GroupMemberResponse
type GroupResponse = groupdomain.GroupResponse
type GroupHandler = grouphandler.GroupHandler
type NotificationHandler = notificationhandler.NotificationHandler
type ProfileHandler = profile.ProfileHandler
type OccurrenceCompletionsResponse = todo.OccurrenceCompletionsResponse
type TodoDetailResponse = todo.TodoDetailResponse
type TodoHandler = todo.TodoHandler

func NewAuthHandler(service authdomain.Service, tokens *authdomain.TokenManager, refresh *authdomain.RefreshStore, cookieSecure bool) *authhandler.AuthHandler {
	return authhandler.NewHTTPHandler(service, tokens, refresh, cookieSecure)
}
func NewCalendarHandler(service calendar.Service) *calendar.CalendarHandler {
	return calendar.NewHTTPHandler(service)
}
func NewEventHandler(service event.Service) *event.EventHandler { return event.NewHTTPHandler(service) }
func NewGroupHandler(service groupdomain.Service) *grouphandler.GroupHandler {
	return grouphandler.NewHTTPHandler(service)
}
func NewNotificationHandler(service notificationdomain.Service, hub *notificationdomain.Hub) *notificationhandler.NotificationHandler {
	return notificationhandler.NewHTTPHandler(service, hub)
}
func NewProfileHandler(service *profile.Service) *profile.ProfileHandler {
	return profile.NewHTTPHandler(service)
}
func NewTodoHandler(service todo.Service) *todo.TodoHandler { return todo.NewHTTPHandler(service) }

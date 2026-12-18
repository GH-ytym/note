package todo

// TodoHandler translates Todo HTTP requests into Todo service calls.
type TodoHandler struct{ service Service }

func NewHTTPHandler(service Service) *TodoHandler { return &TodoHandler{service: service} }

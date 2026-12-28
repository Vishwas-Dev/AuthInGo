package utils

import (
	"encoding/json"
	"net/http"
	"regexp"

	"github.com/go-playground/validator/v10"
)

// 1. Declares the package-level pointer variable
var Validate *validator.Validate

// Allows letters (a-z, A-Z), numbers (0-9), and underscores (_)
var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// 2. Runs automatically once when the package is imported
func init() {
	Validate = NewValidator()
	_ = Validate.RegisterValidation("username", func(fl validator.FieldLevel) bool {
		return usernameRegex.MatchString(fl.Field().String())
	})
}

// 3. Helper constructor that creates and configures the instance
func NewValidator() *validator.Validate {
	return validator.New(validator.WithRequiredStructEnabled())
}

func WriteJsonResponse(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json") // set the content type to application/json
	w.WriteHeader(status)                              // set the status code
	return json.NewEncoder(w).Encode(data)             // Encode the data as JSON and write it to the response
}

func WriteJsonSuccessResponse(w http.ResponseWriter, status int, message string, data any) error {
	response := map[string]any{}

	response["success"] = "success"
	response["message"] = message
	response["data"] = data
	return WriteJsonResponse(w, status, response)
}
func WriteJsonErrorResponse(w http.ResponseWriter, status int, message string, err error) error {
	response := map[string]any{}

	response["status"] = "error"
	response["message"] = message
	response["error"] = err.Error()
	return WriteJsonResponse(w, status, response)
}

func ReadJsonResponse(r *http.Request, result any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // Prevent unknown fields from being included in the json
	return decoder.Decode(result)
}

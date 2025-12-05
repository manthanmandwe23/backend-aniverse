package utils

import (
	"encoding/json"
	"net/http"
)

// Why do we always pass w (the http.ResponseWriter)?
// Because w is the actual connection to the client/browser.
// When your API gets called, Go passes w into the handler.
// Anything you write to w is sent back as the HTTP response.
// In utils.SendSuccess, we need w to send the JSON back to the client.

// so in simple way we created a file named response.go in which we  write code to create standarized response with consistent format where we are using one reusable method for success and err handling.
// inside code firstly we created struct to define what fields will be their in the response like in our case success, message, data. // then we defined 2 helper functions. 1st which is sendsuccess which expect 3 parameter w responsewrite to send response , message and data. we declared the value of each field like for success it is true, and for message take it from api whatever message we will write in api, same goes for data.
// then we set content-type, set the http status code ,and atlast encoded the response. and we done same for senderr helper function.
// is my above explanation is correct or not. if not correct it and give because i want to paste it in my vs code so whenever i forget something i can refer it.

type ApiResponse struct {
	Success  bool     `json:"success"`
	Message string    `json:"message"`
	Data interface{}   `json:"data,omitempty"`
}

func SendSuccess(w http.ResponseWriter, message string, data interface{})  {
	response:= ApiResponse{
		Success: true,
		Message: message,
		Data: data,
	}

	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func SendErr(w http.ResponseWriter, statusCode int, message string)  {
	response:= ApiResponse{
		Success: false,
		Message: message,
	}
	w.Header().Set("content-type", "application/json")
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(response)
}



// ================== Response Helpers (utils/response.go) ==================
//
// In this file, we created a standardized way to send API responses
// with a consistent format across our project.
//
// ✅ Step 1: We defined a struct `ApiResponse`
//    - success → (true/false) whether request worked or not
//    - message → short description about the result
//    - data    → actual response payload (can be nil, optional)
//
// ✅ Step 2: We defined 2 reusable helper functions
//
//    1) SendSuccess(w, message, data)
//       - Parameters:
//            w       → http.ResponseWriter (connection to client)
//            message → success message (string)
//            data    → response data (any type)
//       - What it does:
//            • Creates an ApiResponse with Success = true
//            • Uses message passed from API
//            • Uses data passed from API
//            • Sets "Content-Type" to application/json
//            • Sets HTTP status code = 200 (OK)
//            • Encodes response to JSON and writes it to client
//
//    2) SendErr(w, statusCode, message)
//       - Parameters:
//            w          → http.ResponseWriter
//            statusCode → HTTP status code (e.g., 400, 404, 500)
//            message    → error message
//       - What it does:
//            • Creates an ApiResponse with Success = false
//            • Uses message passed from API
//            • Data is omitted (because of `omitempty` tag)
//            • Sets "Content-Type" to application/json
//            • Sets HTTP status code = given statusCode
//            • Encodes response to JSON and writes it to client
//
// ✅ Why do we always pass "w"?
//    Because `w` (http.ResponseWriter) is the actual connection
//    to the client/browser. Anything we write to `w` is sent back
//    as the HTTP response.
//
// --------------------------------------------------------------------------
// In short:
// This file gives us 2 reusable methods (SendSuccess & SendErr)
// so we don’t repeat JSON response code in every API handler.
// It ensures our API always returns a consistent JSON format.
//
// Example output for success:
// {
//   "success": true,
//   "message": "Course fetched successfully",
//   "data": { ... }
// }
//
// Example output for error:
// {
//   "success": false,
//   "message": "Course not found"
// }


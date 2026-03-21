package main

import (
	"fmt"
	"net/http"
)

type APIHandler struct {}

func (apiH *APIHandler) ServeHTTP(httpRes http.ResponseWriter, req *http.Request) {
	res := fmt.Sprintf("URL.Path = %q\n", req.URL.Path)
	httpRes.Write([]byte(res))
}

func main() {
	var apiHandler APIHandler
	http.ListenAndServe(":8000", &apiHandler)
}
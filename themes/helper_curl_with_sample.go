package themes

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/aubm/postmanerator/postman"
)

// curlSnippetWithSample generates a curl command using sample body from responses if available
func curlSnippetWithSample(request postman.Request) string {
	var curlSnippet string
	payloadReady, _ := regexp.Compile("POST|PUT|PATCH|DELETE")
	curlSnippet += fmt.Sprintf("curl --location '%v'", request.URL)

	// Add headers
	for _, header := range request.Headers {
		curlSnippet += fmt.Sprintf(` \--header '%v: %v'`, header.Name, header.Value)
	}

	// Handle request body
	if payloadReady.MatchString(request.Method) {
		// Use the raw payload if available (this is the sample body)
		if request.PayloadType == "raw" && request.PayloadRaw != "" {
			// Format the body for curl (escape single quotes and newlines)
			escapedBody := strings.ReplaceAll(request.PayloadRaw, "'", "'\\''")
			// Replace newlines with \n for proper formatting
			escapedBody = strings.ReplaceAll(escapedBody, "\n", "\\n")
			curlSnippet += fmt.Sprintf(` \--data '%v'`, escapedBody)
		} else if len(request.PayloadParams) > 0 {
			// Use payload parameters
			if request.PayloadType == "urlencoded" {
				var dataList []string
				for _, data := range request.PayloadParams {
					dataList = append(dataList, fmt.Sprintf("%v=%v", data.Key, data.Value))
				}
				curlSnippet += fmt.Sprintf(` \--data "%v"`, strings.Join(dataList, "&"))
			} else if request.PayloadType == "formdata" {
				for _, data := range request.PayloadParams {
					curlSnippet += fmt.Sprintf(` \--form '%v=%v'`, data.Key, data.Value)
				}
			}
		}
	} else {
		// For GET requests, add query parameters if any
		if len(request.PayloadParams) > 0 {
			var queryParams []string
			for _, param := range request.PayloadParams {
				queryParams = append(queryParams, fmt.Sprintf("%v=%v", param.Key, param.Value))
			}
			if len(queryParams) > 0 {
				// Append query string to URL
				separator := "?"
				if strings.Contains(request.URL, "?") {
					separator = "&"
				}
				curlSnippet = strings.Replace(curlSnippet, request.URL, request.URL+separator+strings.Join(queryParams, "&"), 1)
			}
		}
	}

	return curlSnippet
}


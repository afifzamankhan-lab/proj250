package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"

	"sust-cse-portal/internal/config"
	"sust-cse-portal/internal/db"
	"sust-cse-portal/internal/server"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

var router http.Handler

func init() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	var database *db.DB
	if cfg.HasDatabase() {
		if d, err := db.Connect(cfg); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			if err := d.EnsureSchema(ctx); err != nil {
				log.Printf("serverless schema warning: %v", err)
			}
			cancel()
			database = d
		} else {
			log.Printf("serverless DB connect warning: %v", err)
		}
	}

	router = server.NewRouter(cfg, database)
}

func handler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	reqPath := req.Path
	reqPath = strings.TrimPrefix(reqPath, "/.netlify/functions/api")
	if !strings.HasPrefix(reqPath, "/api/v1") {
		if strings.HasPrefix(reqPath, "/") {
			reqPath = "/api/v1" + reqPath
		} else {
			reqPath = "/api/v1/" + reqPath
		}
	}

	q := url.Values{}
	for k, vals := range req.MultiValueQueryStringParameters {
		for _, v := range vals {
			q.Add(k, v)
		}
	}
	if len(q) == 0 {
		for k, v := range req.QueryStringParameters {
			q.Add(k, v)
		}
	}
	fullURL := reqPath
	if encoded := q.Encode(); encoded != "" {
		fullURL += "?" + encoded
	}

	var bodyReader io.Reader
	if req.IsBase64Encoded {
		decoded, err := base64.StdEncoding.DecodeString(req.Body)
		if err == nil {
			bodyReader = bytes.NewReader(decoded)
		}
	} else {
		bodyReader = strings.NewReader(req.Body)
	}

	httpReq, err := http.NewRequestWithContext(ctx, req.HTTPMethod, fullURL, bodyReader)
	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: http.StatusBadRequest}, nil
	}

	for k, vals := range req.MultiValueHeaders {
		for _, v := range vals {
			httpReq.Header.Add(k, v)
		}
	}
	if len(httpReq.Header) == 0 {
		for k, v := range req.Headers {
			httpReq.Header.Set(k, v)
		}
	}

	if req.RequestContext.Identity.SourceIP != "" {
		httpReq.RemoteAddr = req.RequestContext.Identity.SourceIP + ":0"
	} else if ip := httpReq.Header.Get("X-Nf-Client-Connection-Ip"); ip != "" {
		httpReq.RemoteAddr = ip + ":0"
	} else {
		httpReq.RemoteAddr = "127.0.0.1:0"
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httpReq)

	res := rec.Result()
	defer res.Body.Close()
	resBody, _ := io.ReadAll(res.Body)

	headers := make(map[string]string, len(res.Header))
	multiHeaders := make(map[string][]string, len(res.Header))
	for k, vals := range res.Header {
		multiHeaders[k] = vals
		if len(vals) > 0 {
			headers[k] = vals[0]
		}
	}

	return events.APIGatewayProxyResponse{
		StatusCode:        res.StatusCode,
		Headers:           headers,
		MultiValueHeaders: multiHeaders,
		Body:              string(resBody),
	}, nil
}

func main() {
	_ = time.Local
	lambda.Start(handler)
}

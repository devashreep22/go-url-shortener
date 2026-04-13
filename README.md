# Go URL Shortener 🚀

A simple URL shortener built using Go and Docker.

## Features
- Shorten long URLs
- Redirect to original URL
- Dockerized application

## Tech Stack
- Go
- Docker

## Run Locally
go run main.go

## Run with Docker
docker build -t go-url-shortener .
docker run -p 8080:8080 go-url-shortener

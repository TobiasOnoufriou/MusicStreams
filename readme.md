[![Go](https://github.com/TobiasOnoufriou/MusicStreams/actions/workflows/go.yml/badge.svg?branch=main)](https://github.com/TobiasOnoufriou/MusicStreams/actions/workflows/go.yml)
## What is this project

A backend-focused application designed to securely store and retrieve files in Amazon S3, using Auth0 for user authentication and built with Go. Intended to be expanded on for future projects.

## Installation and Setup 

Config:

Add sufficient parameters to `config.yml` (Auth0 account will need to be created, with details)

Installation:

`go mod tidy`

To Start Server (in root):

`go run .`

Request to:

`localhost:8080/api/v1`

## How to Run Database

`docker run --name music-server -p 5433:5434 -e POSTGRES_PASSWORD=test POSTGRES_USER=test POSTGRES_DB=music rd -d postgres`

## Reflection

This project was created as an opportunity to both learn and showcase the skills I’ve developed over several years of software development. It allowed me to apply best practices across the full development lifecycle, experiment with new technologies, and reinforce core concepts such as system design, authentication, and secure API development, while producing a functional and well-structured application.

One of the main challenges I encountered was authentication. This led me to spend several days on a research spike exploring OAuth, Auth0, and JWTs. Authentication became a key focus because I needed to restrict certain endpoints and ensure that only users who uploaded their own files could access them.

Overall, this project served as a valuable learning experience and a practical demonstration of my backend development capabilities. By overcoming challenges such as implementing secure authentication and access control, I was able to deepen my understanding of modern authentication flows and build a more robust system. The result is a clean, secure, and maintainable backend application that reflects both my technical growth and my ability to research, adapt, and deliver effective solutions.

Skills Displayed:
* Amazon S3 (file storage and retrieval)
* Auth0 (authentication and authorization)
* Go (backend development)
* PostgreSQL (relational data storage)
* CI pipelines (automated testing and builds)
* Docker (containerization)

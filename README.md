# ASCII Art Web — Dockerized

A Go web server that converts user-submitted text into ASCII art banners, containerized with Docker using a multi-stage build.

## Overview

This project builds on the original **ASCII-ART-WEB** project by packaging it into a Docker image and running it as a container. The Go server itself uses only the standard library — no external dependencies.

## Project Structure

```
Dockerize/
├── go.mod
├── main.go
├── handlers/
│   ├── home.go
│   └── asciiart.go
├── generator/
│   └── generator.go
├── templates/
│   └── index.html
├── banners/
│   ├── standard.txt
│   ├── shadow.txt
│   └── thinkertoy.txt
├── Dockerfile
├── .dockerignore
└── README.md
```

## Requirements

- [Docker](https://docs.docker.com/get-docker/) installed and running

## Building the Image

From the project root (same directory as the `Dockerfile`):

```bash
docker build -t ascii-art-web:1.0 .
```

This uses a **multi-stage build**:

1. **Builder stage** (`golang:1.22-alpine`) — compiles the Go source into a single binary.
2. **Runtime stage** (`alpine:latest`) — copies only the compiled binary, `templates/`, and `banners/` into a minimal base image.

This keeps the final image small (~18MB) instead of shipping the full Go toolchain.

## Running the Container

```bash
docker run -d -p 8080:8080 --name ascii-art-container ascii-art-web:1.0
```

- `-d` — runs the container in the background (detached)
- `-p 8080:8080` — maps port 8080 on your machine to port 8080 in the container
- `--name` — gives the container a readable name

Check it's running:

```bash
docker ps
```

## Usage

Open your browser to:

```
http://localhost:8080
```

Enter text, choose a banner style (`standard`, `shadow`, or `thinkertoy`), and submit to generate ASCII art.

## Stopping / Removing the Container

```bash
docker stop ascii-art-container
docker rm ascii-art-container
```

## Cleaning Up Unused Images

Docker builds can leave behind unused ("dangling") intermediate images from previous builds. Clean these up with:

```bash
docker image prune
```

Check current images and their sizes at any time with:

```bash
docker images
```

## Metadata

The image includes the following labels (viewable with `docker inspect ascii-art-web:1.0`):

| Label | Value |
|---|---|
| `maintainer` | mnyapola <onyapolamayan@gmail.com> |
| `description` | ASCII-ART-WEB - Go server that converts text to ASCII banners |
| `version` | 1.0 |

## Collaborators

- Brender Odoyo
- Joe Kolaka

## Notes

- The Go server only uses standard library packages.
- The Dockerfile follows [Docker's official best practices](https://docs.docker.com/develop/develop-images/dockerfile_best-practices/): multi-stage build, minimal base image, `.dockerignore` to reduce build context.
# CHATLIFY - Chatprogram in browser using Web Sockets and written in Go

## Overview

Chatlify is a web-based chat application running in the browser, using Web Sockets for real-time chatting.

## Motivation

This project is the capstone project for the boot.dev online course for backend engineering.

The motivation behind this particular project was to get a deep dive into Go, learning more about Go's inherent net/http package and Web Sockets alongside the Go concurrency features channels and go routines. 

Along the way OAUTH2 protocol was also implemented through the gomniauth package

## Features

- Single Chat Room
- User (client) logs into room via OAUTH2 through Google, GitHub or Facebook
- App can load profile picture in the following order:
  - 1. Uploaded user picture on File Server
    2. Profile picture of Authentication provider (google, github, facebook)
    3. Avatar from gravatar.com (if no account exists standard gravatar placeholder picture will be used)
  - Besides the profile picture the current time of the chat message will be displayed


## Requirements

The [Go](https://go.dev/) toolchain is needed to build and run the program.

My favorite way to install Go: [Webi installer](https://webinstall.dev/webi/)

## Quick Start

To set up and run this project, follow these steps:

1. Clone the repository:

   ```bash
   git clone https://github.com/Alex-Koch-85/chatlify
   ```

   

2. Navigate to the project directory:

   ```bash
   cd chatlify
   ```

   

3. Build the go project

   ```bash
   go build -o chatlify
   ./chatlify
   ```
   
   

## Usage:

Standard port is :8080

```bash
./chatlify --> uses port :8080
```

Login: Open browser and go to:

```bash
http://localhost:8080/chat
```

Choose between Facebook, GitHub or Google to sign in

If you want another profile picture, which you can upload from your disc, you can go to the /upload endpoint:

```bash
http://localhost:8080/upload
```

Afterwards, you can logout and again login to see the new, uploaded profile picture

```bash
http://localhost:8080/logout
```

## Contributing

### Submit a pull request

If you'd like to contribute, please fork the repository and open a pull request to the `main` branch.


Thank you!

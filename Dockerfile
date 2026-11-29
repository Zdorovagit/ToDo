FROM golang:1.27-trixie
WORKDIR /goapp
COPY go.mod ./
RUN go mod download
COPY . .
CMD [ "go", "run", "." ]

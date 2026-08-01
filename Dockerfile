FROM golang:1.26-alpine

WORKDIR /workspace
COPY . .

CMD ["go", "test", "./..."]

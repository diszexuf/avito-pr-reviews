FROM golang:1.24
WORKDIR ${GOPATH}/avito-pr-reviews/
COPY . ${GOPATH}/avito-pr-reviews/
RUN go build -o /build ./cmd/pr-review-service \
    && go clean -cache -modcache
EXPOSE 8080
CMD ["/build"]
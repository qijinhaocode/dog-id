FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy the entire workspace configuration and dependencies
COPY go.work ./
COPY apps/user-service/go.mod apps/user-service/
COPY apps/auth-service/go.mod apps/auth-service/
COPY apps/payment-service/go.mod apps/payment-service/
COPY apps/notification-service/go.mod apps/notification-service/
COPY apps/order-service/go.mod apps/order-service/
COPY apps/school-service/go.mod apps/school-service/
COPY apps/supplier-service/go.mod apps/supplier-service/
COPY libs/logger/go.mod libs/logger/

# Copy the source code
COPY apps/ apps/
COPY libs/ libs/

ARG APP_NAME
RUN if [ -z "$APP_NAME" ]; then echo "APP_NAME argument is required" && exit 1; fi

# Build the specified application
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/main ./apps/${APP_NAME}

FROM alpine:latest

WORKDIR /app

# Copy the compiled binary
COPY --from=builder /app/bin/main .

EXPOSE 8080

CMD ["./main"]

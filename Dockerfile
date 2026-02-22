# Use official Go image
FROM golang:1.25

# Set working directory
WORKDIR /app

# Copy all files
COPY . .

# Build the app
RUN go build -o main .

# Expose port
EXPOSE 8080

# Run the app
CMD ["./main"]
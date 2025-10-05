### Steps

# Build
go build  cmd/main.go

# Execute
go run cmd/main.go

# Fetch 1
curl -X GET http://localhost:8000/api/countries/search?name=India

# Fetch 2
curl -X GET http://localhost:8000/api/countries/search?name=USA
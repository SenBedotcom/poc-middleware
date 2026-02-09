# Default target - show help
help:
	@echo "Available targets:"
	@echo "  ex1  - Run 01-basic-logger example"
	@echo "  ex2  - Run 02-multiple-middleware example"
	@echo "  ex3  - Run 03-conditional-middleware example"
	@echo "  ex4  - Run 04-authentication example"
	@echo "  ex5  - Run 05-rate-limiting example"
	@echo "  ex6  - Run 06-cors example"
	@echo "  ex7  - Run 07-request-id example"
	@echo "  ex8  - Run 08-error-recovery example"
	@echo "  ex9  - Run 09-compression example"
	@echo "  ex10 - Run 10-custom-framework example"
	@echo "  ex11 - Run 11-testing example"
	@echo "  test-ex11 - Run tests for example 11"

# Example 1: Basic Logger
ex1:
	go run examples/01-basic-logger/main.go

# Example 2: Multiple Middleware
ex2:
	go run examples/02-multiple-middleware/main.go

# Example 3: Conditional Middleware
ex3:
	go run examples/03-conditional-middleware/main.go

# Example 4: Authentication
ex4:
	go run examples/04-authentication/main.go

# Example 5: Rate Limiting
ex5:
	go run examples/05-rate-limiting/main.go

# Example 6: CORS
ex6:
	go run examples/06-cors/main.go

# Example 7: Request ID
ex7:
	go run examples/07-request-id/main.go

# Example 8: Error Recovery
ex8:
	go run examples/08-error-recovery/main.go

# Example 9: Compression
ex9:
	go run examples/09-compression/main.go

# Example 10: Custom Framework
ex10:
	go run examples/10-custom-framework/main.go

# Example 11: Testing
ex11:
	go run examples/11-testing/main.go

# Run tests for example 11
test-ex11:
	go test -v examples/11-testing/middleware_test.go examples/11-testing/main.go

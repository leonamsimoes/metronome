PROJECT_NAME 		   = metronome
PROJECT 	 		   = gihub.com/leonamsimoes/metronome
 
install: version build # Install vendor
	@echo "<.:: Running Go tests ::.>"
	go mod vendor
	go install


test: # Run Go tests after starting services
	@echo "<.:: Running Go tests ::.>"
	go test ./... -cover -timeout 5m


lint: # Linter
	@echo "<.:: Lint code ::.>"
	golangci-lint --version ;
	golangci-lint run


quality: test lint
	@echo "<.:: Quality code ::.>"


build: # Build the binary 
	@echo "<.:: Building ::.>"
	go build -o bin/metronome metronome.go


version: # Printing the version
	@echo "<.:: Versions ::.>"
	go version ;
	golangci-lint --version ;
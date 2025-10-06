PROJECT_NAME 		   = metronome
LDFLAGS_PATH 		   = gihub.com/
PROJECT 	 		   = gihub.com/metronome
CI_IMAGE_VERSION	   = 001
DOCKER_REPOSITORY	   = leonamsimoes/projects
FULL_DOCKER_REPOSITORY = ${DOCKER_REPOSITORY}:${PROJECT_NAME}_${CI_IMAGE_VERSION}

 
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

docker:
	@echo "<.:: Docker Image ::.>"
	docker build --tag ${FULL_DOCKER_REPOSITORY} -f misc/docker/Dockerfile .
	docker login
	docker push ${FULL_DOCKER_REPOSITORY}
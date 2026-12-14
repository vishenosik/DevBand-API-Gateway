FROM devband-api-gateway-tools

WORKDIR /app
COPY . .
RUN task test:run-unit-tests --silent

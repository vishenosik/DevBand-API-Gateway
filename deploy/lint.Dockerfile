FROM devband-api-gateway-tools

WORKDIR /app
COPY . .
RUN task lint:run --silent

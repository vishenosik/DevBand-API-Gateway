# Optional TLS edge in front of the host-run gateway (task run-dev).
# APP_HOST_PORT is the public HTTPS port; APP_UPSTREAM is HTTP on the Docker host.
# Supply your own certs at deploy/certs/cert.pem and deploy/certs/key.pem.
{
	auto_https off
	admin off
}

:{$APP_HOST_PORT} {
	tls /certs/cert.pem /certs/key.pem
	reverse_proxy {$APP_UPSTREAM} {
		header_up X-Forwarded-Proto https
		header_up X-Real-IP {remote_host}
		flush_interval -1
		transport http {
			read_timeout 0
			write_timeout 0
		}
	}
}

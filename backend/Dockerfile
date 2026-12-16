FROM golang:1.26-alpine

WORKDIR /app

RUN apk add --no-cache bash

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

EXPOSE 8080
ENTRYPOINT ["sh", "/entrypoint.sh"]

# API seule, dans une image minimale sans droits d'administrateur.
# L'interface sera ajoutée ici quand le front sera choisi.
FROM golang:1.27 AS build
WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api
# Dossier du journal, vide ; une image sans shell ne peut pas le créer elle-même.
RUN mkdir /data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /api /api
# Le volume du journal reprend ce dossier et ses droits : l'API n'écrit que là.
COPY --from=build --chown=65532:65532 /data /data
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/api"]

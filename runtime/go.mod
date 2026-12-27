module github.com/Kev-API/open-media-generation-protocol/runtime

go 1.26.0

require github.com/Kev-API/open-media-generation-protocol/core v0.0.0

replace github.com/Kev-API/open-media-generation-protocol/core => ../core

require (
	github.com/abema/go-mp4 v1.4.1
	github.com/jackc/pgx/v5 v5.9.2
)

require (
	github.com/cyberphone/json-canonicalization v0.0.0-20261011152517-32a48195b9b2
	github.com/google/uuid v1.6.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	golang.org/x/sync v0.20.0 // indirect
	golang.org/x/text v0.37.0 // indirect
)

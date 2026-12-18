module github.com/getcortexlabs/kiln/examples

go 1.27.0

toolchain go1.27.1

require (
	github.com/getcortexlabs/kiln v1.3.0
	github.com/getcortexlabs/kiln/pgstore v1.3.0
	github.com/jackc/pgx/v5 v5.12.0
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	golang.org/x/sync v0.23.0 // indirect
	golang.org/x/text v0.42.0 // indirect
)

replace github.com/getcortexlabs/kiln => ../

replace github.com/getcortexlabs/kiln/pgstore => ../pgstore

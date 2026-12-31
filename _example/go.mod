module github.com/mackee/go-genddl/_example

go 1.26.0

require github.com/mackee/go-genddl v0.0.0-00010101000000-000000000000

require (
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)

replace github.com/mackee/go-genddl => ../

tool github.com/mackee/go-genddl/cmd/genddl

CGO_LDFLAGS = -L/opt/homebrew/opt/openssl@3/lib
CGO_CPPFLAGS= -I/opt/homebrew/opt/openssl@3/include
run:
	  CGO_LDFLAGS="$(CGO_LDFLAGS)" CGO_CPPFLAGS="$(CGO_CPPFLAGS)" go run .
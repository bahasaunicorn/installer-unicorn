.PHONY: uji audit bangun-linux bangun-android bersihkan

uji:
	go test ./...
	go vet ./...
	go run . test

audit:
	go test -race ./...
	go vet ./...

bangun-linux:
	mkdir -p keluaran
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o keluaran/unicorn-linux-x86_64 .

bangun-android:
	mkdir -p keluaran
	CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -trimpath -ldflags='-s -w' -o keluaran/unicorn-android-aarch64 .

bersihkan:
	rm -rf keluaran

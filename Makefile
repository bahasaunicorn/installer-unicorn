.PHONY: uji audit bangun-linux bangun-android bangun-android-x86_64 bangun-deb bangun-deb-x86_64 bangun-deb-semua bersihkan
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
bangun-android-x86_64:
	@ndk="$$${ANDROID_NDK_HOME:-$$${ANDROID_NDK_ROOT:-}}"; \
	if [ -z "$$ndk" ]; then printf '[gagal] Android NDK belum disiapkan (ANDROID_NDK_HOME).\n' >&2; exit 2; fi; \
	cc="$$ndk/toolchains/llvm/prebuilt/linux-x86_64/bin/x86_64-linux-android21-clang"; \
	if [ ! -x "$$cc" ]; then printf '[gagal] compiler NDK tidak ditemukan: %s\n' "$$cc" >&2; exit 2; fi; \
	mkdir -p keluaran; \
	CGO_ENABLED=1 CC="$$cc" GOOS=android GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o keluaran/unicorn-android-x86_64 .
bangun-deb:
	bash skrip/bangun-paket.sh aarch64 arm64
	@printf '[info] Untuk paket x86_64, jalankan: make bangun-deb-x86_64 (memerlukan Android NDK Linux x86_64).\n'
bangun-deb-x86_64:
	bash skrip/bangun-paket.sh x86_64 amd64
bangun-deb-semua: bangun-deb bangun-deb-x86_64

bersihkan:
	rm -rf keluaran

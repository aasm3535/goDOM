$env:GOOS = "js"
$env:GOARCH = "wasm"

Write-Host "Building example app..."
go build -o examples/test_app/main.wasm examples/test_app/main.go

if ($LASTEXITCODE -eq 0) {
    Write-Host "Build successful!"
    Write-Host "Starting server on :8080..."
    # Simple python server for testing, or we could use a go server
    python -m http.server 8080 --directory examples/test_app
} else {
    Write-Host "Build failed."
}

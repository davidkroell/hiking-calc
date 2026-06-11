build:
    mkdir -p public
    GOOS=js GOARCH=wasm go build -trimpath -o public/main.wasm
    cp -rf static/* public
    just minify-build

minify-build:
    ./buildutils/minify -a --recursive -i public/

clean:
    rm -rf public/*

get-minify:
    mkdir -p buildutils/
    curl -sSL -o buildutils/minify.tar.gz https://github.com/tdewolff/minify/releases/download/v2.24.13/minify_linux_amd64.tar.gz
    tar -xzf buildutils/minify.tar.gz -C buildutils/
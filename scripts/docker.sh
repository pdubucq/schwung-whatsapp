# Shared by the scripts: run Docker locally, or - from Git Bash on Windows,
# where it has none - through WSL, with paths translated to /mnt/<drive>/...
#   WSL_DISTRO  the WSL distribution with Docker (default Ubuntu)
#
# Arguments reach WSL through a shell, so never pass shell code as an
# argument: the container side of each script lives in scripts/in-docker/.

if command -v docker > /dev/null 2>&1; then
    run_docker() { docker "$@"; }
    docker_path() { echo "$1"; }
elif command -v wsl.exe > /dev/null 2>&1; then
    run_docker() { MSYS_NO_PATHCONV=1 wsl.exe -d "${WSL_DISTRO:-Ubuntu}" -- docker "$@"; }
    docker_path() { # C:/Users/x -> /mnt/c/Users/x
        local p drive
        p="$(cygpath -m "$1")"; drive="${p%%:*}"
        echo "/mnt/${drive,,}${p#*:}"
    }
else
    echo "FAIL: Docker not found (on Windows, install Docker in WSL)." >&2
    exit 1
fi

# The build image, tagged by the Dockerfile's content so a change rebuilds it.
builder_image() { # $1 repository root; prints the image name
    local tag
    tag="$(sha256sum "$1/scripts/Dockerfile" | cut -c1-12)"
    if ! run_docker image inspect "schwung-whatsapp-builder:$tag" > /dev/null 2>&1; then
        echo "--- building the build image (first run only)" >&2
        run_docker build -q -t "schwung-whatsapp-builder:$tag" "$(docker_path "$1/scripts")" > /dev/null
    fi
    echo "schwung-whatsapp-builder:$tag"
}

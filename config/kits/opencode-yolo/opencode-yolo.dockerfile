# Use Docker's binary without inheriting the mixin's credential requests.
FROM scratch
COPY --from=docker.io/sbx/opencode-mixin:2.6.7 /home/agent/.opencode/bin/opencode /usr/local/libexec/dev/opencode
COPY --chmod=0755 opencode /usr/local/bin/opencode

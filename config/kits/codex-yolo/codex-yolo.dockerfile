FROM node:24-bookworm-slim AS build
RUN npm install --prefix /tmp/cli --no-audit --no-fund @openai/codex@0.180.0 \
 && mkdir -p /out/usr/local/libexec/dev/codex-package \
 && cp -a /tmp/cli/node_modules/@openai/codex-linux-*/vendor/*/. /out/usr/local/libexec/dev/codex-package/ \
 && ln -s "$(find /out/usr/local/libexec/dev/codex-package -type f -name codex -printf 'codex-package/%P')" /out/usr/local/libexec/dev/codex \
 && /out/usr/local/libexec/dev/codex --version

FROM scratch
COPY --from=build /out/ /
COPY --chmod=0755 codex /usr/local/bin/codex

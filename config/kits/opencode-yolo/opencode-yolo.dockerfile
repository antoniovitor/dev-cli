FROM node:24-bookworm-slim AS build
RUN npm install --prefix /tmp/cli --no-audit --no-fund @opencode/cli@2.6.7 \
 && install -D /tmp/cli/node_modules/@opencode/cli/bin/opencode.exe /out/usr/local/libexec/dev/opencode \
 && /out/usr/local/libexec/dev/opencode --version

FROM scratch
COPY --from=build /out/ /
COPY --chmod=0755 opencode /usr/local/bin/opencode

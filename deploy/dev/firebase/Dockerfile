# Firebase Auth Emulator and Emulator UI for local development only (#20).
# Never part of a production image.
FROM node:22-slim

WORKDIR /emulator
COPY package.json package-lock.json ./
RUN npm ci --omit=dev --no-audit --no-fund && npm cache clean --force \
 && chown node:node /emulator

USER node
ENV PATH=/emulator/node_modules/.bin:$PATH
# Download the Emulator UI at build time, so starting needs no network.
RUN firebase setup:emulators:ui

COPY firebase.json ./
# A demo- project ID never reaches a real Firebase project.
CMD ["firebase", "emulators:start", "--only", "auth", "--project", "demo-sz-app"]

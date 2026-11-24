FROM node:26.8.1
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
CMD [ "npm", "run", "dev", "--", "--host", "0.0.0.0" ]

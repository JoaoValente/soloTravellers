export const environment = {
  production: true,
  // Same origin: the frontend's nginx proxies /api/ to the gateway, so the built
  // app works on whatever host serves it.
  apiUrl: ''
};

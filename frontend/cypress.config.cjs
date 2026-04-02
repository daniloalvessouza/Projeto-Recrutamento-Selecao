const { defineConfig } = require('cypress');

module.exports = defineConfig({
  video: false,
  screenshotOnRunFailure: true,
  e2e: {
    baseUrl: process.env.CYPRESS_BASE_URL || 'http://localhost:5173',
    env: {
      apiUrl: process.env.CYPRESS_API_URL || 'http://localhost:8081/api',
      healthUrl: process.env.CYPRESS_HEALTH_URL || 'http://localhost:8081/health',
    },
    specPattern: 'cypress/e2e/**/*.cy.{js,jsx,ts,tsx}',
    supportFile: false,
  },
});

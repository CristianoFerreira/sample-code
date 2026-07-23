const { createApp } = require("./app");

const PORT = process.env.PORT || 5006;

createApp().listen(PORT, () => {
  console.log(`Listening on http://localhost:${PORT}`);
});

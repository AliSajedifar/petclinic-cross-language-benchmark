const createApp = require("./src/app");

const app = createApp();
const PORT = process.env.PORT || 8001;

app.listen(PORT, () => {
  console.log(`PetClinic (Node.js) listening on http://localhost:${PORT}`);
});

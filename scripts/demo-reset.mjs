const api = process.env.API_BASE_URL || "http://localhost:8080";

const response = await fetch(`${api}/demo/reset`, {
  method: "POST",
  headers: {
    "content-type": "application/json",
    "x-persona-id": "usr-admin"
  }
});

if (!response.ok) {
  const text = await response.text();
  throw new Error(`Demo reset failed: ${response.status} ${text}`);
}

const payload = await response.json();
console.log(`Demo reset complete: ${payload.data.message}`);


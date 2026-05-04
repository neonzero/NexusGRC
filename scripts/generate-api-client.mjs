import { copyFileSync, mkdirSync } from "node:fs";
import { dirname, resolve } from "node:path";

const source = resolve("api-specs/nexusgrc.openapi.yaml");
const target = resolve("apps/web/src/generated/nexusgrc.openapi.yaml");

mkdirSync(dirname(target), { recursive: true });
copyFileSync(source, target);
console.log(`OpenAPI contract staged for client generation: ${target}`);

import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const BE_URL = process.env.BE_URL || "http://localhost:8080/api/v1";
const { accounts } = JSON.parse(
  fs.readFileSync(path.join(__dirname, "accounts.json"), "utf8")
);

async function main() {
  console.log(`Seeding ${accounts.length} test accounts to ${BE_URL}...`);
  for (const acc of accounts) {
    if (acc.role === "admin") {
      console.log(`- Skip ${acc.email} (admin di-seed otomatis oleh backend)`);
      continue;
    }
    try {
      const res = await fetch(`${BE_URL}/auth/register`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          name: acc.name,
          email: acc.email,
          password: acc.password,
        }),
      });
      const text = await res.text();
      console.log(`- ${acc.email} (${acc.level_name}/${acc.role}): HTTP ${res.status} ${text.slice(0, 80)}`);
    } catch (err) {
      console.error(`- Gagal konek ke BE untuk ${acc.email}:`, err.message);
    }
  }
}

main();

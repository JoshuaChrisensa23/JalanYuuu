import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT_DIR = path.resolve(__dirname, "..");
const FE_DIR = path.join(ROOT_DIR, "fe-jalanyuu");

const FE_URL = process.env.FE_URL || "http://localhost:3000";
const BE_URL = process.env.BE_URL || "http://localhost:8080/api/v1";

const accountsData = JSON.parse(
  fs.readFileSync(path.join(__dirname, "accounts.json"), "utf8")
);

function evaluateLevel(metrics) {
  const {
    saved_count = 0,
    review_count = 0,
    trips_15km_count = 0,
    trips_40km_count = 0,
  } = metrics;
  if (trips_40km_count >= 15 && review_count >= 50) {
    return { level: 5, level_name: "Traveler" };
  }
  if (trips_15km_count >= 21) {
    return { level: 4, level_name: "Guider" };
  }
  if (review_count >= 30) {
    return { level: 3, level_name: "Reviewer" };
  }
  if (saved_count >= 45) {
    return { level: 2, level_name: "Looker" };
  }
  return { level: 1, level_name: "NewBee" };
}

test("1. Akun uji mencakup seluruh 5 Level User dan seluruh Role (Guest, User, Owner, Admin)", () => {
  assert.equal(accountsData.guest.role, "guest");

  const roles = new Set(accountsData.accounts.map((a) => a.role));
  assert.ok(roles.has("user"), "Harus ada akun role user");
  assert.ok(roles.has("owner"), "Harus ada akun role owner");
  assert.ok(roles.has("admin"), "Harus ada akun role admin");

  const userLevels = new Set(
    accountsData.accounts.filter((a) => a.role === "user").map((a) => a.level)
  );
  for (const lvl of [1, 2, 3, 4, 5]) {
    assert.ok(userLevels.has(lvl), `Harus ada akun user untuk Level ${lvl}`);
  }

  for (const acc of accountsData.accounts) {
    assert.ok(acc.email && acc.email.includes("@"), `Email valid untuk ${acc.id}`);
    assert.ok(acc.password && acc.password.length >= 8, `Password valid untuk ${acc.id}`);
    if (acc.role === "user") {
      const evaluated = evaluateLevel(acc.metrics);
      assert.equal(
        evaluated.level,
        acc.level,
        `Evaluasi level ${acc.name} harus Level ${acc.level}`
      );
      assert.equal(evaluated.level_name, acc.level_name);
    }
  }
});

test("2. Boundary rules Sistem 5 Level sesuai PRD", () => {
  assert.equal(evaluateLevel({ saved_count: 44 }).level_name, "NewBee");
  assert.equal(evaluateLevel({ saved_count: 45 }).level_name, "Looker");
  assert.equal(evaluateLevel({ review_count: 29 }).level_name, "NewBee");
  assert.equal(evaluateLevel({ review_count: 30 }).level_name, "Reviewer");
  assert.equal(evaluateLevel({ trips_15km_count: 20 }).level_name, "NewBee");
  assert.equal(evaluateLevel({ trips_15km_count: 21 }).level_name, "Guider");
  assert.equal(
    evaluateLevel({ trips_40km_count: 15, review_count: 49 }).level_name,
    "Reviewer"
  );
  assert.equal(
    evaluateLevel({ trips_40km_count: 15, review_count: 50 }).level_name,
    "Traveler"
  );
});

test("3. Konfigurasi FE: Kategori Point Location, PWA, dan MapLibre Worker", () => {
  const categoriesFile = fs.readFileSync(
    path.join(FE_DIR, "src", "lib", "categories.ts"),
    "utf8"
  );
  for (const slug of ["alam", "kuliner", "budaya", "keluarga", "spot-foto"]) {
    assert.ok(
      categoriesFile.includes(`"${slug}"`) || categoriesFile.includes(`${slug}:`),
      `Kategori ${slug} harus ada di categories.ts`
    );
  }

  assert.ok(
    fs.existsSync(path.join(FE_DIR, "public", "maplibre-gl-worker.mjs")),
    "public/maplibre-gl-worker.mjs harus tersedia untuk MapLibre"
  );
  assert.ok(
    fs.existsSync(path.join(FE_DIR, "public", "sw.js")),
    "public/sw.js harus tersedia untuk PWA"
  );
  assert.ok(
    fs.existsSync(path.join(FE_DIR, "src", "app", "manifest.ts")),
    "src/app/manifest.ts harus tersedia untuk PWA"
  );

  const mapFile = fs.readFileSync(
    path.join(FE_DIR, "src", "components", "map", "LiveTimeMap.tsx"),
    "utf8"
  );
  assert.ok(
    mapFile.includes("tiles.openfreemap.org"),
    "LiveTimeMap harus menggunakan OpenFreeMap"
  );
  assert.ok(
    mapFile.includes('setWorkerUrl("/maplibre-gl-worker.mjs")'),
    "LiveTimeMap harus memanggil setWorkerUrl"
  );
});

test("4. Integrasi Frontend Live (jika server FE berjalan)", async (t) => {
  try {
    const res = await fetch(FE_URL, { signal: AbortSignal.timeout(2000) });
    if (!res.ok) {
      t.skip(`FE merespons HTTP ${res.status}`);
      return;
    }
  } catch {
    t.skip(`FE server tidak aktif di ${FE_URL} (lewati uji HTTP live)`);
    return;
  }

  const routes = [
    "/",
    "/saved",
    "/trips",
    "/profile",
    "/auth/login",
    "/auth/register",
    "/owner/claim",
    "/owner/dashboard",
    "/admin",
    "/offline",
    "/manifest.webmanifest",
  ];

  for (const route of routes) {
    const res = await fetch(`${FE_URL}${route}`);
    assert.equal(res.status, 200, `Rute FE ${route} harus mengembalikan HTTP 200`);
  }
});

test("5. Integrasi Backend API & RBAC Live (jika server BE berjalan)", async (t) => {
  try {
    const health = await fetch(`${BE_URL.replace("/api/v1", "")}/health`, {
      signal: AbortSignal.timeout(2000),
    });
    if (!health.ok) {
      t.skip(`BE health check HTTP ${health.status}`);
      return;
    }
  } catch {
    t.skip(`BE server tidak aktif di ${BE_URL} (lewati uji API live)`);
    return;
  }

  // Public Guest endpoints
  for (const ep of ["/categories", "/maps/nearby", "/destinations/top-rating"]) {
    const res = await fetch(`${BE_URL}${ep}`);
    assert.equal(res.status, 200, `Endpoint publik ${ep} harus HTTP 200`);
  }

  // Guest blocked from protected endpoints
  const unauthSaved = await fetch(`${BE_URL}/saved-destinations`);
  assert.equal(unauthSaved.status, 401, "Guest tidak boleh akses /saved-destinations");

  const unauthAdmin = await fetch(`${BE_URL}/admin/owner-claims`);
  assert.equal(unauthAdmin.status, 401, "Guest tidak boleh akses /admin/owner-claims");
});

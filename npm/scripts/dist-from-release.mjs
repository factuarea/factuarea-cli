#!/usr/bin/env node
// Rehace el dist/ que espera build-packages.mjs a partir de los archives de un GitHub Release ya publicado.
//
// Sirve para publicar en npm una versión cuyo job de npm falló, sin volver a compilar: los binarios son los mismos
// que se firmaron. Espera en dist/ los archives y checksums.txt (`gh release download`), extrae el binario de cada
// uno y escribe dist/artifacts.json. La integridad la comprueba build-packages.mjs contra checksums.txt.
//
// Uso: node scripts/dist-from-release.mjs <version>

import { execFileSync } from "node:child_process";
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const REPO_ROOT = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const DIST_DIR = join(REPO_ROOT, "dist");

function fail(message) {
  console.error(`dist-from-release: ${message}`);
  process.exit(1);
}

const version = process.argv[2];
if (!version) fail("falta la versión. Uso: node scripts/dist-from-release.mjs <version>");

const checksums = join(DIST_DIR, "checksums.txt");
if (!existsSync(checksums)) fail(`no existe ${checksums}: descarga antes los ficheros del release.`);

const artifacts = [];
for (const line of readFileSync(checksums, "utf8").split("\n")) {
  const name = line.trim().split(/\s+/)[1];
  const match = name?.match(/^factuarea_(.+)_(darwin|linux|windows)_(amd64|arm64)\.(tar\.gz|zip)$/);
  if (!match) continue;
  const [, archiveVersion, goos, goarch, format] = match;
  if (archiveVersion !== version) fail(`${name} no es de la versión ${version}.`);
  const archive = join(DIST_DIR, name);
  if (!existsSync(archive)) fail(`falta ${name}, que está en checksums.txt.`);

  const binary = goos === "windows" ? "factuarea.exe" : "factuarea";
  const outDir = join(DIST_DIR, `release_${goos}_${goarch}`);
  mkdirSync(outDir, { recursive: true });
  if (format === "zip") execFileSync("unzip", ["-q", "-o", archive, binary, "-d", outDir]);
  else execFileSync("tar", ["-xzf", archive, "-C", outDir, binary]);

  artifacts.push({ type: "Archive", goos, goarch, path: join("dist", name) });
  artifacts.push({ type: "Binary", goos, goarch, path: join("dist", `release_${goos}_${goarch}`, binary) });
}

if (artifacts.length === 0) fail("checksums.txt no nombra ningún archive de la CLI.");
writeFileSync(join(DIST_DIR, "artifacts.json"), JSON.stringify(artifacts, null, 2) + "\n");
console.log(`dist-from-release: ${artifacts.length / 2} archives de la ${version}`);

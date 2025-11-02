import fs from "fs";
import path from "path";
import { fileURLToPath } from "url";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const artifactsDir = path.join(__dirname, "../artifacts"); // Dossier Hardhat
const buildDir = path.join(__dirname, "../build");

if (!fs.existsSync(buildDir)) fs.mkdirSync(buildDir);

// Parcours récursif des fichiers JSON d'artifacts
function getArtifactFiles(dir) {
    let files = [];
    for (const file of fs.readdirSync(dir)) {
        const fullPath = path.join(dir, file);
        if (fs.statSync(fullPath).isDirectory()) {
            files = files.concat(getArtifactFiles(fullPath));
        } else if (file.endsWith(".json")) {
            files.push(fullPath);
        }
    }
    return files;
}

// Boucle sur tous les artifacts
const artifactFiles = getArtifactFiles(artifactsDir);

for (const filePath of artifactFiles) {
    const fileName = path.basename(filePath, ".json");
    try {
        const artifact = JSON.parse(fs.readFileSync(filePath, "utf8"));

        if (!artifact.abi || !artifact.bytecode) continue; // Ignore si pas de contrat

        fs.writeFileSync(path.join(buildDir, `${fileName}.abi`), JSON.stringify(artifact.abi, null, 2));
        fs.writeFileSync(path.join(buildDir, `${fileName}.bin`), artifact.bytecode);

        console.log(`✅ ${fileName}: ABI + BIN générés`);
    } catch (err) {
        console.warn(`⚠️ Impossible de traiter ${filePath}:`, err.message);
    }
}

console.log("Tous les artefacts sont générés dans build/");

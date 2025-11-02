import fs from "fs";
import path from "path";
import { execSync } from "child_process";
import { fileURLToPath } from "url";

// Remplacer __dirname en ES module
const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const buildDir = path.join(__dirname, "../build");   // Où se trouvent tes ABI/BIN
const goDir = path.join(__dirname, "../contracts");  // Où tu veux générer les fichiers .go

if (!fs.existsSync(goDir)) fs.mkdirSync(goDir, { recursive: true });

// Parcours tous les fichiers .abi
const abiFiles = fs.readdirSync(buildDir).filter(f => f.endsWith(".abi"));

for (const abiFile of abiFiles) {
    const name = path.basename(abiFile, ".abi"); // Nom du contrat
    const abiPath = path.join(buildDir, `${name}.abi`);
    const binPath = path.join(buildDir, `${name}.bin`);
    const goOut = path.join(goDir, `${name}.go`);

    const cmd = `abigen --abi ${abiPath} --bin ${binPath} --pkg contracts --type ${name} --out ${goOut}`;
    console.log(`Running: ${cmd}`);

    try {
        execSync(cmd, { stdio: "inherit" });
        console.log(`✅ ${name}.go généré`);
    } catch (err) {
        console.error(`⚠️ Erreur pour ${name}:`, err.message);
    }
}

console.log("Tous les fichiers Go ont été générés !");

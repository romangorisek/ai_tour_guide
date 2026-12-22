import { execFileSync } from "node:child_process";
import { fileURLToPath } from "node:url";

export const apiBinary = fileURLToPath(new URL(".out/api", import.meta.url));

export default function buildApi(): void {
  execFileSync("go", ["build", "-o", apiBinary, "./cmd/api"], {
    cwd: fileURLToPath(new URL("../../be", import.meta.url)),
    stdio: "inherit",
  });
}

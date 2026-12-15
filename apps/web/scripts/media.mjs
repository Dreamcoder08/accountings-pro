import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync, statSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "playwright";

const BASE_URL = process.env.MEDIA_BASE_URL ?? "http://localhost:3000";
const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(scriptDir, "../../..");
const outDir = path.join(repoRoot, "docs/assets");

async function ensureServer() {
  try {
    const response = await fetch(BASE_URL, { signal: AbortSignal.timeout(3000) });
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`);
    }
  } catch (error) {
    console.error(`Cannot reach ${BASE_URL}: ${error.message}`);
    console.error("Start the app first (make dev-web or make run-api + bun run dev).");
    process.exit(1);
  }
}

async function captureScreenshots(browser) {
  const shots = [
    { name: "hero-briefing-dark", path: "/", theme: "dark", heading: "Executive Briefing" },
    { name: "hero-briefing-light", path: "/", theme: "light", heading: "Executive Briefing" },
    { name: "copilot-ingestion", path: "/copilot", theme: "dark", heading: /What would you like/ },
    { name: "ledger-studio", path: "/ledger", theme: "dark", heading: "Double-Entry Ledger" },
    { name: "exceptions-queue", path: "/exceptions", theme: "dark", heading: "Exception Queue" },
    { name: "trial-balance", path: "/trial-balance", theme: "dark", heading: /Trial Balance/ },
  ];

  for (const shot of shots) {
    const context = await browser.newContext({
      viewport: { width: 1600, height: 900 },
      deviceScaleFactor: 1,
      colorScheme: shot.theme,
    });
    const page = await context.newPage();
    await page.addInitScript((theme) => {
      try {
        localStorage.setItem("accountings-pro-theme", theme);
      } catch {
        // Ignore storage access failures in fresh contexts.
      }
    }, shot.theme);
    await page.goto(`${BASE_URL}${shot.path}`, { waitUntil: "networkidle" });
    await page.getByRole("heading", { name: shot.heading }).first().waitFor();
    await page.evaluate(() => document.fonts.ready);
    await page.waitForTimeout(800);
    await page.screenshot({ path: path.join(outDir, `${shot.name}.png`) });
    await context.close();
    console.log(`captured ${shot.name}.png (1600x900)`);
  }
}

async function recordWalkthrough(browser) {
  const workDir = mkdtempSync(path.join(tmpdir(), "accountings-media-"));
  const context = await browser.newContext({
    viewport: { width: 1600, height: 900 },
    deviceScaleFactor: 1,
    colorScheme: "dark",
    recordVideo: { dir: workDir, size: { width: 1600, height: 900 } },
  });
  let contextClosed = false;

  try {
    const page = await context.newPage();
    await page.addInitScript(() => {
      try {
        localStorage.setItem("accountings-pro-theme", "dark");
      } catch {
        // Ignore storage access failures in fresh contexts.
      }
    });

    // Executive briefing + Command Palette
    await page.goto(`${BASE_URL}/`, { waitUntil: "networkidle" });
    await page.getByRole("heading", { name: "Executive Briefing" }).first().waitFor();
    await page.evaluate(() => document.fonts.ready);
    await page.waitForTimeout(1800);
    await page.keyboard.press("Control+K");
    await page.waitForTimeout(900);
    await page.getByLabel("Command palette search").fill("ledger");
    await page.waitForTimeout(900);
    await page.keyboard.press("Escape");
    await page.waitForTimeout(600);

    // Copilot ingestion with the sample invoice
    await page.goto(`${BASE_URL}/copilot`, { waitUntil: "networkidle" });
    await page.getByRole("heading", { name: /What would you like/ }).first().waitFor();
    await page.waitForTimeout(1400);
    const sampleButton = page.getByRole("button", { name: "Try Sample Invoice" });
    if (await sampleButton.isVisible().catch(() => false)) {
      await sampleButton.click();
      await page.waitForTimeout(3200);
    }

    // Ledger studio
    await page.goto(`${BASE_URL}/ledger`, { waitUntil: "networkidle" });
    await page.getByRole("heading", { name: "Double-Entry Ledger" }).first().waitFor();
    await page.waitForTimeout(2600);

    // Exception queue filtering
    await page.goto(`${BASE_URL}/exceptions`, { waitUntil: "networkidle" });
    await page.getByRole("heading", { name: "Exception Queue" }).first().waitFor();
    await page.waitForTimeout(1800);
    const allFilter = page.getByRole("button", { name: /^All \(/ });
    if (await allFilter.isVisible().catch(() => false)) {
      await allFilter.click();
      await page.waitForTimeout(1100);
    }
    const openFilter = page.getByRole("button", { name: /^Open \(/ });
    if (await openFilter.isVisible().catch(() => false)) {
      await openFilter.click();
      await page.waitForTimeout(1100);
    }

    // Trial balance
    await page.goto(`${BASE_URL}/trial-balance`, { waitUntil: "networkidle" });
    await page.getByRole("heading", { name: /Trial Balance/ }).first().waitFor();
    await page.waitForTimeout(2400);

    // Templates modal
    await page.goto(`${BASE_URL}/templates`, { waitUntil: "networkidle" });
    await page.getByRole("heading", { name: "Templates Library" }).first().waitFor();
    await page.waitForTimeout(1400);
    const newTemplate = page.getByRole("button", { name: "New Template" });
    if (await newTemplate.isVisible().catch(() => false)) {
      await newTemplate.click();
      await page.waitForTimeout(1800);
      await page.keyboard.press("Escape");
      await page.waitForTimeout(600);
    }

    const video = page.video();
    await context.close();
    contextClosed = true;
    const webmPath = await video.path();

    const mp4Path = path.join(outDir, "demo.mp4");
    execFileSync(
      "ffmpeg",
      [
        "-y",
        "-i",
        webmPath,
        "-vf",
        "scale=1600:900:flags=lanczos",
        "-c:v",
        "libx264",
        "-pix_fmt",
        "yuv420p",
        "-crf",
        "20",
        "-movflags",
        "+faststart",
        "-an",
        mp4Path,
      ],
      { stdio: "ignore" },
    );
    execFileSync(
      "ffmpeg",
      [
        "-y",
        "-i",
        mp4Path,
        "-vf",
        "fps=12,scale=960:540:flags=lanczos,split[s0][s1];[s0]palettegen=max_colors=192[p];[s1][p]paletteuse=dither=bayer:bayer_scale=3",
        "-loop",
        "0",
        path.join(outDir, "demo.gif"),
      ],
      { stdio: "ignore" },
    );
    console.log(
      `recorded demo.mp4 (1600x900, ${Math.round(statSync(mp4Path).size / 1024)} KiB) and demo.gif (960x540)`,
    );
  } finally {
    if (!contextClosed) {
      await context.close().catch(() => {});
    }
    rmSync(workDir, { recursive: true, force: true });
  }
}

await ensureServer();
const browser = await chromium.launch();
try {
  await captureScreenshots(browser);
  await recordWalkthrough(browser);
} finally {
  await browser.close();
}

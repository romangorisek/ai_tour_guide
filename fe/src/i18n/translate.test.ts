import { describe, expect, it } from "vitest";
import { translate } from "./translate";

describe("translate", () => {
  it("uses the Guide Language's own text", () => {
    expect(
      translate("sl", "app.name", {
        en: { "app.name": "AI Tour Guide" },
        sl: { "app.name": "AI vodič" },
      }),
    ).toBe("AI vodič");
  });

  it("falls back to English for a key the Guide Language lacks", () => {
    expect(
      translate("sl", "app.name", {
        en: { "app.name": "AI Tour Guide" },
        sl: {},
      }),
    ).toBe("AI Tour Guide");
  });

  it("falls back to English for a Guide Language without a file", () => {
    expect(
      translate("ja", "app.name", { en: { "app.name": "AI Tour Guide" } }),
    ).toBe("AI Tour Guide");
  });

  it("shows the key itself when even English lacks it", () => {
    expect(translate("en", "missing.key", { en: {} })).toBe("missing.key");
  });
});

import { describe, expect, it } from "vitest";
import { nodeTagBadgeClass, splitModelNodeTag } from "./nodeBadge";

describe("splitModelNodeTag", () => {
  it("parses standard node tags", () => {
    const parsed = splitModelNodeTag("Flagship Chat LLM · [alpha+beta]");
    expect(parsed.cleanName).toBe("Flagship Chat LLM");
    expect(parsed.nodeTag).toBe("alpha+beta");
    expect(parsed.badgeClass).toContain("rose");
  });

  it("parses GPU-granular node tags with colon and range", () => {
    const multiGpu = splitModelNodeTag("Multimodal Vision LLM · [gpu-worker:G0-1]");
    expect(multiGpu.cleanName).toBe("Multimodal Vision LLM");
    expect(multiGpu.nodeTag).toBe("gpu-worker:G0-1");
    expect(multiGpu.badgeClass).toContain("emerald");

    const singleGpu = splitModelNodeTag("Image Generation Turbo · [gpu-worker:G2]");
    expect(singleGpu.cleanName).toBe("Image Generation Turbo");
    expect(singleGpu.nodeTag).toBe("gpu-worker:G2");
    expect(singleGpu.badgeClass).toContain("emerald");
  });

  it("returns original name when no tag is present", () => {
    const parsed = splitModelNodeTag("Plain Model Name");
    expect(parsed.cleanName).toBe("Plain Model Name");
    expect(parsed.nodeTag).toBeNull();
    expect(parsed.badgeClass).toBe("");
  });

  it("assigns distinct classes per node pool", () => {
    expect(nodeTagBadgeClass("gpu-worker:G0-1")).toContain("emerald");
    expect(nodeTagBadgeClass("gamma")).toContain("violet");
    expect(nodeTagBadgeClass("epsilon")).toContain("teal");
    expect(nodeTagBadgeClass("alpha+beta")).toContain("rose");
    expect(nodeTagBadgeClass("beta")).toContain("amber");
    expect(nodeTagBadgeClass("alpha")).toContain("blue");
  });
});

import { describe, expect, it } from "vitest";
import { getModelCatalogEntry } from "./modelCatalog";

describe("getModelCatalogEntry", () => {
  it("resolves canonical model IDs case-insensitively", () => {
    const ds = getModelCatalogEntry("DeepSeek-V4.1-Flash-1214");
    expect(ds).not.toBeNull();
    expect(ds?.releaseDate).toBe("2026-12-14");
    expect(ds?.hfUrl).toContain("huggingface.co/deepseek-ai/");
    expect(ds?.modelScopeUrl).toContain("modelscope.cn/models/deepseek-ai/");
  });

  it("strips runtime/quantization suffixes and deployment prefixes", () => {
    expect(getModelCatalogEntry("qwen3.8-27b-sglang")?.releaseDate).toBe("2026-08-14");
    expect(getModelCatalogEntry("llama-3.1-8b-nvfp4")?.vendor).toBe("Meta");
    expect(getModelCatalogEntry("minimax-h3-2x")?.vendor).toContain("MiniMax");
    expect(getModelCatalogEntry("gpu-qwen4-35b-a3b")?.releaseDate).toBe("2026-12-03");
    expect(getModelCatalogEntry("worker-qwen3-reranker-8b-bf16")?.vendor).toContain("Qwen");
  });

  it("returns null for unknown model IDs", () => {
    expect(getModelCatalogEntry("demo-custom-private-model")).toBeNull();
    expect(getModelCatalogEntry("")).toBeNull();
  });
});

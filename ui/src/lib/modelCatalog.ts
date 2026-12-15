export interface ModelCatalogEntry {
  releaseDate: string;
  vendor: string;
  params?: string;
  summary: string;
  hfUrl?: string;
  modelScopeUrl?: string;
}

/**
 * Curated open-weights model catalog for the Model Details tab.
 * Keys are canonical lowercase model identifiers; `getModelCatalogEntry`
 * normalizes common node prefixes and quantization/runtime suffixes so
 * user-defined deployment IDs resolve automatically.
 */
const CATALOG: Record<string, ModelCatalogEntry> = {
  "deepseek-v4.1-flash-1214": {
    releaseDate: "2026-12-14",
    vendor: "DeepSeek 深度求索",
    params: "763B 总参（552B MoE + 196B Engram）",
    summary:
      "DeepSeek V4.1 Flash 1214 版本，原生多模态（文本 + 视觉）稀疏混合专家模型，支持 1M 原生上下文、深度思考与并行工具调用，大幅优化长程 Agent、代码工程与 Computer Use 表现。",
    hfUrl: "https://huggingface.co/deepseek-ai/DeepSeek-V4.1-Flash-1214",
    modelScopeUrl: "https://www.modelscope.cn/models/deepseek-ai/DeepSeek-V4.1-Flash-1214",
  },
  "qwen4-35b-a3b": {
    releaseDate: "2026-12-03",
    vendor: "阿里通义 Qwen",
    params: "35B 总参 / 3B 激活 MoE + PLE",
    summary:
      "通义千问新一代 Qwen4 35B-A3B 稀疏混合专家模型，集成 PLE（Engram N-gram）条件记忆与原生 1M 上下文，支持多模态视觉理解、深度思考与 Agent 工具调用，以低激活参数实现高吞吐与高质量推理。",
    hfUrl: "https://huggingface.co/Qwen/Qwen4-35B-A3B",
    modelScopeUrl: "https://www.modelscope.cn/models/Qwen/Qwen4-35B-A3B",
  },
  "qwen3.8-flash-next": {
    releaseDate: "2026-08-24",
    vendor: "阿里通义 Qwen",
    params: "稀疏 MoE 旗舰架构",
    summary:
      "通义千问 Qwen3.8 系列高速稀疏推理模型，兼顾长上下文理解、复杂代码生成与低延迟输出，原生支持深度思考与函数调用。",
    hfUrl: "https://huggingface.co/Qwen/Qwen3.8-Flash-Next",
    modelScopeUrl: "https://www.modelscope.cn/models/Qwen/Qwen3.8-Flash-Next",
  },
  "qwen3.8-27b": {
    releaseDate: "2026-08-14",
    vendor: "阿里通义 Qwen",
    params: "27B 稠密模型",
    summary:
      "通义千问 Qwen3.8 27B 稠密主力模型，具备出色的中英文综合推理、数学与代码能力，支持超长上下文、视觉多模态理解、深度思考与工具调用。",
    hfUrl: "https://huggingface.co/Qwen/Qwen3.8-27B",
    modelScopeUrl: "https://www.modelscope.cn/models/Qwen/Qwen3.8-27B",
  },
  "qwen3.6-35b-a3b": {
    releaseDate: "2026-04-16",
    vendor: "阿里通义 Qwen",
    params: "35B 总参 / 3B 激活 MoE",
    summary:
      "通义千问 Qwen3.6 35B-A3B 多模态混合专家模型，在轻量化激活开销下提供优秀的对话、推理与代码能力，兼顾吞吐效率与生成质量。",
    hfUrl: "https://huggingface.co/Qwen/Qwen3.6-35B-A3B",
    modelScopeUrl: "https://www.modelscope.cn/models/Qwen/Qwen3.6-35B-A3B",
  },
  "qwen-image-2.1-turbo": {
    releaseDate: "2026-10-09",
    vendor: "阿里通义 Qwen",
    params: "文生图加速扩散模型",
    summary:
      "通义千问 Qwen-Image 2.1 Turbo 快速文生图模型，擅长中英文复杂文本渲染、海报排版与写实风格图像生成，极少推理步数即可出图。",
    hfUrl: "https://huggingface.co/Qwen/Qwen-Image-2.1-Turbo",
    modelScopeUrl: "https://www.modelscope.cn/models/Qwen/Qwen-Image-2.1-Turbo",
  },
  "glm-5.3-flash": {
    releaseDate: "2026-08-26",
    vendor: "智谱 Z.AI",
    params: "320B 总参 / 18B 激活混合稀疏 MoE",
    summary:
      "智谱开源旗舰 GLM-5.3 Flash，采用混合稀疏 + 线性注意力架构，原生支持 1M 上下文、深度思考与复杂工具调用，中文理解与代码能力位居开源前列。",
    hfUrl: "https://huggingface.co/zai-org/GLM-5.3-Flash",
    modelScopeUrl: "https://www.modelscope.cn/models/ZhipuAI/GLM-5.3-Flash",
  },
  "glm-4-9b-0414": {
    releaseDate: "2025-04-14",
    vendor: "智谱 Z.AI",
    params: "9B 稠密模型",
    summary:
      "智谱 GLM-4 0414 系列 9B 轻量主力模型，以小尺寸实现出色的中文指令遵循、代码编写与函数调用效果，推理响应迅捷。",
    hfUrl: "https://huggingface.co/zai-org/GLM-4-9B-0414",
    modelScopeUrl: "https://www.modelscope.cn/models/ZhipuAI/GLM-4-9B-0414",
  },
  "gpt-oss-120b": {
    releaseDate: "2025-08-05",
    vendor: "OpenAI",
    params: "117B 总参 / 5.1B 激活 MoE",
    summary:
      "OpenAI 开源权重旗舰推理模型 gpt-oss-120b，采用原生 MXFP4 MoE 架构，支持可调节推理力度、工具调用与结构化输出，擅长复杂推理与代码分析。",
    hfUrl: "https://huggingface.co/openai/gpt-oss-120b",
    modelScopeUrl: "https://www.modelscope.cn/models/openai-mirror/gpt-oss-120b",
  },
  "muse-glimmer-30b": {
    releaseDate: "2026-08-09",
    vendor: "Meta",
    params: "30B 级高效推理模型",
    summary:
      "Meta 开源的 Muse Glimmer 30B 模型，主打轻快响应与均衡的通用问答、逻辑分析及创作能力。",
    hfUrl: "https://huggingface.co/meta-models/Muse-Glimmer-30B",
    modelScopeUrl: "https://www.modelscope.cn/models/meta-models/Muse-Glimmer-30B",
  },
  "nemotron-3.5-lightning": {
    releaseDate: "2026-08-04",
    vendor: "NVIDIA",
    params: "30B 总参 / 3B 激活 Hybrid Mamba-Transformer MoE",
    summary:
      "NVIDIA Nemotron 3.5 Lightning 混合 Mamba-Transformer MoE 模型，针对低延迟高吞吐推理深度优化，支持长上下文高效推理与工具调用。",
    hfUrl: "https://huggingface.co/nvidia/NVIDIA-Nemotron-3.5-Lightning-30B-A3B-NVFP4",
    modelScopeUrl: "https://www.modelscope.cn/models/nv-community/NVIDIA-Nemotron-3.5-Lightning-30B-A3B-NVFP4",
  },
  "minimax-h3": {
    releaseDate: "2026-07-28",
    vendor: "MiniMax 稀宇科技",
    params: "开源视频生成模型",
    summary:
      "MiniMax H3 开源视频生成模型，支持文生视频、首尾帧图生视频（FL2V）与音视频联合生成，画面连贯性与运动物理表现突出。",
    hfUrl: "https://huggingface.co/MiniMaxAI/MiniMax-H3",
    modelScopeUrl: "https://www.modelscope.cn/models/MiniMax/MiniMax-H3",
  },
  "mineru-4": {
    releaseDate: "2026-09-10",
    vendor: "OpenDataLab 书生",
    params: "MinerU 4 文档解析管线",
    summary:
      "OpenDataLab 推出的 MinerU 4 高精度文档解析引擎，可将复杂 PDF、论文、表格、公式与扫描件精准转换为结构化 Markdown/JSON。",
    hfUrl: "https://huggingface.co/opendatalab/MinerU-4_models_torch",
    modelScopeUrl: "https://www.modelscope.cn/models/OpenDataLab/MinerU-4_models_torch",
  },
  "llama-3.1-8b-instruct": {
    releaseDate: "2024-07-23",
    vendor: "Meta",
    params: "8B 稠密模型",
    summary:
      "Meta 经典开源 8B 指令微调模型，支持 128K 上下文与多语言工具调用，常作为 8B 级别基准对比与轻量部署主力模型。",
    hfUrl: "https://huggingface.co/meta-llama/Llama-3.1-8B-Instruct",
    modelScopeUrl: "https://www.modelscope.cn/models/LLM-Research/Meta-Llama-3.1-8B-Instruct",
  },
  "gemma-4-e4b-it": {
    releaseDate: "2026-03-02",
    vendor: "Google DeepMind",
    params: "E4B 有效 4B 端侧全模态模型",
    summary:
      "Google DeepMind 推出的 Gemma 4 E4B 全模态指令模型，原生支持文本、图像、音频理解与内置思考推理，在轻量级参数下具备极高的多模态与多语言性价比。",
    hfUrl: "https://huggingface.co/google/gemma-4-E4B-it",
    modelScopeUrl: "https://www.modelscope.cn/models/google/gemma-4-E4B-it",
  },
  "ministral-3-8b-instruct": {
    releaseDate: "2025-12-02",
    vendor: "Mistral AI",
    params: "8B 视觉语言模型",
    summary:
      "Mistral AI 推出的 Ministral 3 8B 端侧多模态指令模型（2512 版），兼具高效视觉理解、结构化输出与函数调用能力。",
    hfUrl: "https://huggingface.co/mistralai/Ministral-3-8B-Instruct-2512",
    modelScopeUrl: "https://www.modelscope.cn/models/mistralai/Ministral-3-8B-Instruct-2512",
  },
  "sensenova-u1.6": {
    releaseDate: "2026-11-16",
    vendor: "商汤 SenseNova 日日新",
    params: "8B-MoT 8-Step Turbo 统一视觉生成",
    summary:
      "商汤日日新 SenseNova U1.6 统一视觉理解与生成模型（8B Mixture-of-Transformers），支持 8 步极速文生图与图像编辑，中文语义对齐表现优秀。",
    hfUrl: "https://huggingface.co/sensenova/SenseNova-U1.6-8B-MoT",
    modelScopeUrl: "https://www.modelscope.cn/models/SenseNova/SenseNova-U1.6-8B-MoT",
  },
  "qwen3-reranker-8b": {
    releaseDate: "2025-06-05",
    vendor: "阿里通义 Qwen",
    params: "8B 语义重排序模型",
    summary:
      "通义千问 Qwen3-Reranker 8B 多语言检索重排模型，在 MTEB/CMTEB 与代码检索基准中表现优异，专为 RAG 精排场景打造。",
    hfUrl: "https://huggingface.co/Qwen/Qwen3-Reranker-8B",
    modelScopeUrl: "https://www.modelscope.cn/models/Qwen/Qwen3-Reranker-8B",
  },
  "qwen3-asr": {
    releaseDate: "2026-01-28",
    vendor: "阿里通义 Qwen",
    params: "1.7B 语音识别模型",
    summary:
      "通义千问 Qwen3-ASR 1.7B 端到端自动语音识别模型，支持中英文及多语种、方言与噪声场景下的高准确率转写。",
    hfUrl: "https://huggingface.co/Qwen/Qwen3-ASR-1.7B",
    modelScopeUrl: "https://www.modelscope.cn/models/Qwen/Qwen3-ASR-1.7B",
  },
  "qwen3-tts": {
    releaseDate: "2026-01-22",
    vendor: "阿里通义 Qwen",
    params: "1.7B 语音合成模型（12Hz CustomVoice）",
    summary:
      "通义千问 Qwen3-TTS 1.7B 高自然度语音合成模型，基于 12Hz 语音分词器，支持多音色定制与自然情感停顿控制。",
    hfUrl: "https://huggingface.co/Qwen/Qwen3-TTS-12Hz-1.7B-CustomVoice",
    modelScopeUrl: "https://www.modelscope.cn/models/Qwen/Qwen3-TTS-12Hz-1.7B-CustomVoice",
  },
  "qwen2.5-omni-7b": {
    releaseDate: "2025-03-27",
    vendor: "阿里通义 Qwen",
    params: "7B 端到端全模态模型",
    summary:
      "通义千问 Qwen2.5-Omni 7B 端到端实时全模态模型，采用 Thinker-Talker 架构，支持文本、音频、图像、视频实时流式输入与自然语音同步输出。",
    hfUrl: "https://huggingface.co/Qwen/Qwen2.5-Omni-7B",
    modelScopeUrl: "https://www.modelscope.cn/models/Qwen/Qwen2.5-Omni-7B",
  },
};

const ALIASES: Record<string, string> = {
  "deepseek-v4.1-flash": "deepseek-v4.1-flash-1214",
  "llama-3.1-8b": "llama-3.1-8b-instruct",
  "meta-llama-3.1-8b-instruct": "llama-3.1-8b-instruct",
  "ministral-3-8b-instruct-2512": "ministral-3-8b-instruct",
  "qwen3-asr-1.7b": "qwen3-asr",
  "qwen3-tts-1.7b": "qwen3-tts",
  "sensenova-u1.6-8b-mot": "sensenova-u1.6",
};

const RUNTIME_SUFFIX_RE =
  /-(?:sglang|vllm|llamacpp|ollama|nvfp4|mxfp4|fp8|fp4|bf16|fp16|int8|int4|q8_0|q4_k_m|gguf|exl3|tp\d+|\d+x)$/i;

function lookupCanonical(key: string): ModelCatalogEntry | null {
  const mapped = ALIASES[key] ?? key;
  return CATALOG[mapped] ?? null;
}

function stripRuntimeSuffixes(id: string): string {
  let cur = id;
  for (let i = 0; i < 4; i++) {
    const next = cur.replace(RUNTIME_SUFFIX_RE, "");
    if (next === cur) break;
    cur = next;
  }
  return cur;
}

export function getModelCatalogEntry(modelId: string): ModelCatalogEntry | null {
  const raw = modelId.trim().toLowerCase();
  if (!raw) return null;

  // 1. Direct match or alias match
  const direct = lookupCanonical(raw);
  if (direct) return direct;

  // 2. Strip runtime/quantization suffixes (e.g. qwen3.8-27b-sglang, llama-3.1-8b-nvfp4)
  const stripped = stripRuntimeSuffixes(raw);
  const byStripped = lookupCanonical(stripped);
  if (byStripped) return byStripped;

  // 3. Strip an optional deployment prefix before the first "-" (e.g. gpu-qwen4-35b-a3b)
  const dashIdx = stripped.indexOf("-");
  if (dashIdx > 0 && dashIdx < stripped.length - 1) {
    const withoutPrefix = stripped.slice(dashIdx + 1);
    const byPrefix = lookupCanonical(withoutPrefix);
    if (byPrefix) return byPrefix;
  }

  return null;
}

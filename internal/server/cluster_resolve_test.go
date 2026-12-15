package server

import (
	"testing"

	"github.com/mostlygeek/llama-swap/internal/config"
)

func TestResolveProcWorkload(t *testing.T) {
	idx := buildClusterModelIndex(map[string]config.ModelConfig{
		"demo-vlm-vision": {
			Name:  "Multimodal Vision LLM (TP2) · [gpu-worker]",
			Proxy: "http://127.0.0.1:28001",
		},
		"demo-chat-fast": {
			Name:         "Fast Chat LLM · [alpha]",
			Proxy:        "http://127.0.0.1:28002",
			UseModelName: "Fast-Chat-32B",
		},
		"demo-chat-large": {
			Name:  "Flagship Chat LLM · [alpha+beta]",
			Proxy: "http://127.0.0.1:9001",
		},
	})

	cases := []struct {
		name      string
		raw       string
		chain     string
		wantLabel string
		wantKind  string
		wantID    string
	}{
		{
			name:      "remote worker vllm via tunnel port",
			raw:       "VLLM::Worker_TP0",
			chain:     "VLLM::Worker_TP0 || VLLM::EngineCore || /srv/llama-swap-zh/envs/vllm/bin/python -m vllm.entrypoints.openai.api_server --model /srv/models/Vision-35B --served-model-name demo-vlm-vision --port 18001",
			wantLabel: "Multimodal Vision LLM (TP2) · TP0",
			wantKind:  "model",
			wantID:    "demo-vlm-vision",
		},
		{
			name:      "remote worker via served-model-name",
			raw:       "VLLM::Worker_TP1",
			chain:     "VLLM::Worker_TP1 || python -m vllm.entrypoints.openai.api_server --model /srv/models/Fast-Chat-32B --served-model-name Fast-Chat-32B --port 18099",
			wantLabel: "Fast Chat LLM · TP1",
			wantKind:  "model",
			wantID:    "demo-chat-fast",
		},
		{
			name:      "external vllm with lora",
			raw:       "VLLM::EngineCore",
			chain:     "VLLM::EngineCore || /vllm/bin/vllm serve /srv/models/Qwen-32B-GPTQ-INT4 --port 31210 --enable-lora --lora-modules a=b",
			wantLabel: "Qwen-32B-GPTQ-INT4 (LoRA)",
			wantKind:  "model",
			wantID:    "",
		},
		{
			name:      "external fsdp training job",
			raw:       "/usr/bin/python",
			chain:     "/usr/bin/python -u /job/train_model.py || python -m accelerate.commands.launch --fsdp_transformer_layer_cls_to_wrap DemoDiTTransformerBlock",
			wantLabel: "训练任务 · DemoDiT (FSDP)",
			wantKind:  "training",
			wantID:    "",
		},
		{
			name:      "ray serve replica",
			raw:       "ray::ServeReplica:rag-app:SharedRAG",
			chain:     "ray::ServeReplica:rag-app:SharedRAG",
			wantLabel: "Ray · SharedRAG",
			wantKind:  "model",
			wantID:    "",
		},
		{
			name:      "huggingface hub cache path",
			raw:       "inference-worker /hf/hub/models--example-org--demo-chat-large-FP8/snapshots/abc",
			chain:     "inference-worker /hf/hub/models--example-org--demo-chat-large-FP8/snapshots/abc",
			wantLabel: "Flagship Chat LLM",
			wantKind:  "model",
			wantID:    "demo-chat-large",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotLabel, gotKind, gotID := resolveProcWorkload(tc.raw, tc.chain, idx)
			if gotLabel != tc.wantLabel || gotKind != tc.wantKind || gotID != tc.wantID {
				t.Fatalf("got (%q, %q, %q), want (%q, %q, %q)", gotLabel, gotKind, gotID, tc.wantLabel, tc.wantKind, tc.wantID)
			}
		})
	}
}

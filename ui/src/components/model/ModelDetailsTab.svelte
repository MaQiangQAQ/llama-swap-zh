<script lang="ts">
  import type { Model } from "../../lib/types";
  import { capabilityLabels } from "../../lib/capabilities";
  import { getModelCatalogEntry } from "../../lib/modelCatalog";
  import { splitModelNodeTag } from "../../lib/nodeBadge";
  import * as Card from "$lib/components/ui/card/index.js";
  import Tag from "../Tag.svelte";
  import { Building2, Calendar, Cpu, ExternalLink, Info, Server } from "@lucide/svelte";

  interface Props {
    model: Model;
  }

  let { model }: Props = $props();

  let catalog = $derived(getModelCatalogEntry(model.id));
  let parsedName = $derived(splitModelNodeTag(model.name || model.id));

  let capabilities = $derived.by(() => {
    const caps = model?.capabilities ?? {};
    return Object.entries(caps).filter(([, v]) => v);
  });
</script>

<div class="flex flex-col gap-3 pb-4 sm:gap-4">
  <article>
    <Card.Root class="shrink-0 gap-0 overflow-hidden py-0">
      <Card.Header class="flex flex-wrap items-center justify-between gap-2 border-b px-4 py-2.5">
        <div class="flex items-center gap-2">
          <Info class="size-4 text-primary" />
          <Card.Title class="text-sm font-semibold">模型简介</Card.Title>
        </div>
        {#if catalog?.releaseDate}
          <span class="bg-muted text-muted-foreground inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-xs font-medium tabular-nums">
            <Calendar class="size-3" />
            发布于 {catalog.releaseDate}
          </span>
        {/if}
      </Card.Header>

      <Card.Content class="space-y-3.5 p-4 text-sm">
        {#if catalog}
          <dl class="grid grid-cols-1 gap-2.5 text-xs sm:grid-cols-3">
            <div class="bg-muted/40 flex items-center gap-2 rounded-lg border px-3 py-2">
              <Building2 class="text-muted-foreground size-3.5 shrink-0" />
              <div class="min-w-0">
                <dt class="text-muted-foreground">研发机构</dt>
                <dd class="text-foreground truncate font-medium">{catalog.vendor}</dd>
              </div>
            </div>

            <div class="bg-muted/40 flex items-center gap-2 rounded-lg border px-3 py-2">
              <Calendar class="text-muted-foreground size-3.5 shrink-0" />
              <div class="min-w-0">
                <dt class="text-muted-foreground">发布时间</dt>
                <dd class="text-foreground font-medium tabular-nums">{catalog.releaseDate}</dd>
              </div>
            </div>

            {#if catalog.params}
              <div class="bg-muted/40 flex items-center gap-2 rounded-lg border px-3 py-2">
                <Cpu class="text-muted-foreground size-3.5 shrink-0" />
                <div class="min-w-0">
                  <dt class="text-muted-foreground">架构规模</dt>
                  <dd class="text-foreground truncate font-medium" title={catalog.params}>
                    {catalog.params}
                  </dd>
                </div>
              </div>
            {:else if parsedName.nodeTag}
              <div class="bg-muted/40 flex items-center gap-2 rounded-lg border px-3 py-2">
                <Server class="text-muted-foreground size-3.5 shrink-0" />
                <div class="min-w-0">
                  <dt class="text-muted-foreground">运行节点</dt>
                  <dd class="text-foreground font-mono font-medium">{parsedName.nodeTag}</dd>
                </div>
              </div>
            {/if}
          </dl>

          <p class="text-foreground/90 leading-relaxed">{catalog.summary}</p>

          {#if catalog.hfUrl || catalog.modelScopeUrl}
            <footer class="flex flex-wrap items-center gap-2 pt-1">
              {#if catalog.hfUrl}
                <a
                  href={catalog.hfUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  class="border-border bg-background hover:bg-muted inline-flex items-center gap-1.5 rounded-md border px-3 py-1.5 text-xs font-medium transition-colors"
                >
                  <span aria-hidden="true">🤗</span>
                  <span>Hugging Face 模型主页</span>
                  <ExternalLink class="text-muted-foreground size-3" />
                </a>
              {/if}
              {#if catalog.modelScopeUrl}
                <a
                  href={catalog.modelScopeUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  class="border-border bg-background hover:bg-muted inline-flex items-center gap-1.5 rounded-md border px-3 py-1.5 text-xs font-medium transition-colors"
                >
                  <span aria-hidden="true">⚡</span>
                  <span>魔搭 ModelScope 主页</span>
                  <ExternalLink class="text-muted-foreground size-3" />
                </a>
              {/if}
            </footer>
          {/if}
        {:else if model.description}
          <p class="text-foreground/90 leading-relaxed">{model.description}</p>
        {:else}
          <p class="text-muted-foreground">暂未收录该模型的详细说明。</p>
        {/if}
      </Card.Content>
    </Card.Root>
  </article>

  <article>
    <Card.Root class="shrink-0 gap-0 overflow-hidden py-0">
      <Card.Header class="border-b px-4 py-2.5">
        <Card.Title class="text-sm font-semibold">模型能力</Card.Title>
      </Card.Header>
      <Card.Content class="p-3.5">
        {#if capabilities.length === 0}
          <span class="text-muted-foreground text-sm">未上报任何能力信息。</span>
        {:else}
          <div class="flex flex-wrap gap-1.5">
            {#each capabilities as [key] (key)}
              <Tag>{capabilityLabels[key] ?? key}</Tag>
            {/each}
          </div>
        {/if}
      </Card.Content>
    </Card.Root>
  </article>
</div>

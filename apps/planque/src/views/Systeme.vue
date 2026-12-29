<template>
  <div class="mx-auto max-w-3xl space-y-6 pb-16">
    <!-- Onglets underline plats -->
    <div class="flex items-center gap-5 border-b text-xs font-medium">
      <button
        type="button"
        class="relative inline-flex items-center gap-1.5 rounded-t-sm pb-2.5 cursor-pointer transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
        :class="activeTab === 'general' ? 'text-foreground' : 'text-muted-foreground hover:text-foreground'"
        @click="activeTab = 'general'"
      >
        <span>Général</span>
        <span
          v-if="(system.daemonErrorsSummary?.open_count ?? 0) > 0"
          class="inline-flex h-4 min-w-4 items-center justify-center rounded-full bg-destructive px-1 text-[10px] font-medium text-destructive-foreground"
        >
          {{ system.daemonErrorsSummary?.open_count }}
        </span>
        <span v-if="activeTab === 'general'" class="absolute inset-x-0 bottom-0 h-[2px] rounded-t bg-foreground"></span>
      </button>
      <button
        type="button"
        class="relative rounded-t-sm pb-2.5 cursor-pointer transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
        :class="activeTab === 'keys' ? 'text-foreground' : 'text-muted-foreground hover:text-foreground'"
        @click="activeTab = 'keys'"
      >
        Clés &amp; IA
        <span v-if="activeTab === 'keys'" class="absolute inset-x-0 bottom-0 h-[2px] rounded-t bg-foreground"></span>
      </button>
    </div>

    <!-- ═══ GÉNÉRAL ═══ -->
    <div v-show="activeTab === 'general'" class="space-y-8">
      <!-- Santé du robot : 1 ligne + pastilles compactes -->
      <section class="space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
            <span class="size-2 rounded-full" :class="system.daemon && !system.error ? 'bg-emerald-500' : 'bg-warning'"></span>
            <span class="font-medium">{{ system.daemon && !system.error ? 'Robot en ligne' : 'Robot hors ligne' }}</span>
            <span class="text-muted-foreground">Uptime {{ uptime }}</span>
            <span class="text-muted-foreground">{{ cycles }} cycles</span>
            <span class="text-muted-foreground">{{ lastCycle }}</span>
          </div>
          <div class="flex items-center gap-1.5">
            <Button variant="ghost" size="sm" :disabled="system.loading" @click="refresh">
              <RefreshCwIcon class="size-3" :class="system.loading ? 'animate-spin' : ''" />
              Rafraîchir
            </Button>
            <Button variant="outline" size="sm" :disabled="system.scanning" @click="scan">
              <PlayIcon class="size-3" />
              Scan
            </Button>
          </div>
        </div>

        <div v-if="system.bricks.length > 0" class="flex flex-wrap gap-1.5">
          <span
            v-for="b in system.bricks"
            :key="b.type"
            class="inline-flex items-center gap-1.5 rounded-full border border-border/80 bg-muted/20 px-2.5 py-0.5 text-[11px]"
            :title="b.lastError || statusLabel(b)"
          >
            <span class="size-1.5 rounded-full" :class="dotClass(b.status)"></span>
            <span>{{ b.label }}</span>
          </span>
        </div>
        <p v-if="system.error" class="text-xs text-destructive">{{ system.error }}</p>
      </section>

      <!-- Erreurs pipeline (observabilité unifiée) -->
      <DaemonErrorsPanel />

      <!-- Journaux -->
      <section class="space-y-1">
        <h2 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground pb-1">Journaux</h2>
        <div class="divide-y divide-border/60 border-y border-border/60">
          <div class="flex items-center justify-between gap-4 py-3">
            <span class="text-xs font-medium">Niveau de détail</span>
            <Select
              :model-value="store.systeme.niveauLogs"
              @update:model-value="(v) => { store.systeme.niveauLogs = String(v ?? 'INFO'); store.markDirty() }"
            >
              <SelectTrigger class="h-8 w-32 text-xs">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="DEBUG">DEBUG</SelectItem>
                <SelectItem value="INFO">INFO</SelectItem>
                <SelectItem value="WARN">WARN</SelectItem>
                <SelectItem value="ERROR">ERROR</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="flex items-center justify-between gap-4 py-3">
            <span class="text-xs font-medium">Rétention (jours)</span>
            <Input
              type="number"
              class="h-8 w-24 text-xs"
              :model-value="store.systeme.garderLogsJours"
              @update:model-value="(v) => { store.systeme.garderLogsJours = Number(v); store.markDirty() }"
            />
          </div>
          <div class="flex items-center justify-between gap-4 py-3">
            <span class="text-xs font-medium">Miroir temps réel</span>
            <Switch
              :model-value="store.systeme.miroirLogs"
              @update:model-value="(v: boolean) => { store.systeme.miroirLogs = v; store.markDirty() }"
            />
          </div>
        </div>
      </section>

      <!-- Équipe -->
      <section class="space-y-1">
        <h2 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground pb-1">Équipe</h2>
        <div class="divide-y divide-border/60 border-y border-border/60">
          <div v-if="auth.isAuthenticated && auth.user" class="flex items-center justify-between gap-4 py-3">
            <div class="flex items-center gap-2.5 min-w-0">
              <div class="size-7 shrink-0 overflow-hidden rounded-full bg-muted flex items-center justify-center text-xs font-semibold">
                <img v-if="auth.user.avatar" :src="auth.user.avatar" :alt="auth.user.name" class="h-full w-full object-cover" />
                <span v-else>{{ (auth.user.name || auth.user.email || 'U')[0] }}</span>
              </div>
              <div class="min-w-0">
                <p class="text-xs font-medium truncate">{{ auth.user.name }}</p>
                <p class="text-[11px] text-muted-foreground truncate">{{ auth.user.email }}</p>
              </div>
            </div>
            <div class="flex shrink-0 items-center gap-2">
              <span class="rounded-md bg-muted px-2 py-0.5 text-[10px] font-semibold uppercase">{{ auth.user.role || 'Membre' }}</span>
              <Button variant="ghost" size="sm" class="hover:text-destructive" @click="auth.logout()">
                Déconnecter
              </Button>
            </div>
          </div>
          <div v-else class="flex items-center justify-between gap-4 py-3">
            <span class="text-xs text-muted-foreground">Non connecté</span>
            <Button size="sm" variant="outline" class="h-7 text-xs" @click="auth.login">Connexion qoe.fi</Button>
          </div>
        </div>
      </section>

      <details class="group" @toggle="(e: Event) => { if ((e.target as HTMLDetailsElement).open) system.fetchCycles() }">
        <summary class="cursor-pointer list-none text-xs font-medium text-muted-foreground hover:text-foreground inline-flex items-center gap-1">
          <ChevronRightIcon class="size-3.5 transition-transform group-open:rotate-90" />
          <span>Cycles récents ({{ system.cycles.length }})</span>
        </summary>
        <div class="mt-2 border-l-2 border-border pl-4 space-y-1.5 text-[11px]">
          <p v-if="!system.cycles.length" class="text-muted-foreground">Aucun cycle chargé.</p>
          <div
            v-for="c in system.cycles"
            :key="c.id"
            class="flex flex-wrap items-center justify-between gap-2 border-b border-border/40 pb-1.5"
          >
            <div class="flex items-center gap-2 min-w-0">
              <span class="size-1.5 rounded-full shrink-0" :class="c.error ? 'bg-destructive' : 'bg-emerald-500'"></span>
              <span class="font-mono text-foreground">#{{ c.id }}</span>
              <span class="text-muted-foreground">{{ c.source }}</span>
              <span v-if="c.error" class="truncate text-destructive max-w-[260px]">{{ c.error }}</span>
            </div>
            <span class="font-mono text-[10px] text-muted-foreground">{{ c.durationMs }} ms · {{ relTime(c.started_at) }}</span>
          </div>
        </div>
      </details>

      <details class="group" @toggle="(e: Event) => { if ((e.target as HTMLDetailsElement).open) system.fetchLogs() }">
        <summary class="cursor-pointer list-none text-xs font-medium text-muted-foreground hover:text-foreground inline-flex items-center gap-1">
          <ChevronRightIcon class="size-3.5 transition-transform group-open:rotate-90" />
          <span>Journal du daemon ({{ system.logs.length }})</span>
        </summary>
        <div class="mt-2 max-h-64 overflow-y-auto rounded-md border border-border/70 bg-muted/20 p-2 font-mono text-[10px] leading-relaxed">
          <p v-if="!system.logs.length" class="text-muted-foreground p-1">Aucun log récent.</p>
          <div v-for="(entry, idx) in system.logs" :key="idx" class="flex gap-2 border-b border-border/30 py-0.5 last:border-b-0">
            <span class="shrink-0 text-muted-foreground">{{ entry.ts.slice(11, 19) }}</span>
            <span class="shrink-0 w-10" :class="entry.level === 'ERROR' ? 'text-destructive' : entry.level === 'WARN' ? 'text-warning' : 'text-emerald-400'">{{ entry.level }}</span>
            <span class="shrink-0 text-muted-foreground">[{{ entry.node }}]</span>
            <span class="min-w-0 break-words text-foreground/90">{{ entry.message }}</span>
          </div>
        </div>
      </details>

      <details class="group">
        <summary class="cursor-pointer list-none text-xs font-medium text-muted-foreground hover:text-foreground inline-flex items-center gap-1">
          <ChevronRightIcon class="size-3.5 transition-transform group-open:rotate-90" />
          <span>Stockage &amp; fichiers</span>
        </summary>
        <ul class="mt-2 space-y-1 border-l-2 border-border pl-4 font-mono text-[11px] text-muted-foreground">
          <li>daemon/config/config.yaml</li>
          <li>daemon/config/site-settings.json</li>
          <li>daemon/config/.secrets.yaml</li>
          <li>data/pipeline.db</li>
          <li>api.qoe.fi</li>
        </ul>
      </details>
    </div>

    <!-- ═══ CLÉS & IA (quotas + token + accordéons compacts) ═══ -->
    <div v-show="activeTab === 'keys'" class="space-y-6">
      <!-- Matrice Quotas 4 clés × 6 modèles -->
      <section class="space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Quotas IA (4 clés × 6 modèles)</h2>
            <p class="text-[11px] text-muted-foreground">Reset quotidien PT dans {{ resetCountdown }}</p>
          </div>
          <Button variant="ghost" size="sm" :disabled="system.quotasLoading" @click="system.fetchQuotas()">
            <RefreshCwIcon class="size-3" :class="system.quotasLoading ? 'animate-spin' : ''" />
            Actualiser
          </Button>
        </div>

        <div v-if="system.quotas && system.quotas.keys.length > 0" class="overflow-x-auto rounded-lg border border-border">
          <table class="w-full min-w-[640px] border-collapse text-left text-[11px]">
            <thead>
              <tr class="border-b border-border bg-muted/30 text-[10px] uppercase tracking-wider text-muted-foreground">
                <th class="px-3 py-2 font-medium">Clé</th>
                <th v-for="col in quotaColumns" :key="col.id" class="px-2 py-2 font-medium">
                  {{ col.label }}
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border/60">
              <tr v-for="keyRow in system.quotas.keys" :key="keyRow.keyId">
                <td class="px-3 py-2.5 align-top">
                  <p class="font-medium text-foreground">{{ keyRow.label }}</p>
                  <p class="font-mono text-[10px] text-muted-foreground">{{ keyRow.provider }}</p>
                </td>
                <td v-for="col in quotaColumns" :key="col.id" class="px-2 py-2.5 align-top">
                  <template v-if="slotFor(keyRow, col.id)">
                    <div class="space-y-1 min-w-[82px]">
                      <div class="flex items-center justify-between gap-1 font-mono text-[10px]">
                        <span :class="slotStatusClass(slotFor(keyRow, col.id)!)">
                          {{ slotFor(keyRow, col.id)!.used }}/{{ slotFor(keyRow, col.id)!.limit || '∞' }}
                        </span>
                        <span v-if="slotFor(keyRow, col.id)!.rpm > 0" class="text-muted-foreground">
                          {{ slotFor(keyRow, col.id)!.rpm }}r
                        </span>
                      </div>
                      <Progress
                        :model-value="quotaPct(slotFor(keyRow, col.id)!.used, slotFor(keyRow, col.id)!.limit)"
                        class="h-1"
                        :class="slotBarClass(slotFor(keyRow, col.id)!)"
                      />
                      <p v-if="slotFor(keyRow, col.id)!.exhausted" class="text-[9px] text-destructive">Épuisé</p>
                      <p v-else-if="isSlotCoolingDown(slotFor(keyRow, col.id)!)" class="text-[9px] text-warning">Cooldown</p>
                    </div>
                  </template>
                  <span v-else class="text-muted-foreground/50">n/d</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="rounded-md border border-border/70 px-3 py-2.5 text-xs text-muted-foreground">
          {{ system.quotasError ? `Impossible de lire les quotas (${system.quotasError}).` : 'Endpoint /api/quotas inactif ou aucun relevé disponible.' }}
        </p>
      </section>

      <!-- Pool de clés Gemini -->
      <section class="space-y-3 border-t border-border/60 pt-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Pool de clés Gemini</h2>
            <p class="text-[11px] text-muted-foreground">{{ poolCapacityLabel }}</p>
          </div>
          <Button variant="ghost" size="sm" class="h-7 text-xs" :disabled="geminiPoolLoading" @click="fetchGeminiKeyPool">
            <RefreshCwIcon class="size-3" :class="geminiPoolLoading ? 'animate-spin' : ''" />
            Actualiser
          </Button>
        </div>

        <div v-if="geminiKeyPool.length > 0" class="divide-y divide-border/60 border-y border-border/60">
          <div
            v-for="item in geminiKeyPool"
            :key="`${item.source}-${item.index}`"
            class="flex items-center justify-between gap-3 py-2"
          >
            <div class="flex min-w-0 items-center gap-2">
              <span class="shrink-0 rounded bg-muted px-1.5 py-0.5 font-mono text-[10px] font-medium text-muted-foreground">
                #{{ item.index }}
              </span>
              <span class="truncate font-mono text-xs text-foreground">{{ item.masked }}</span>
              <span
                class="shrink-0 rounded-full border px-2 py-0.5 text-[10px] font-medium"
                :class="item.source === 'env'
                  ? 'border-border/80 bg-muted/40 text-muted-foreground'
                  : 'border-emerald-500/30 bg-emerald-500/10 text-emerald-400'"
              >
                {{ item.source === 'env' ? 'ENV' : 'Studio' }}
              </span>
            </div>
            <Button
              v-if="item.removable"
              variant="ghost"
              size="sm"
              class="h-7 shrink-0 px-2 text-xs text-muted-foreground hover:text-destructive"
              :disabled="removingKeyIndex === item.index"
              @click="removeGeminiKey(item.index)"
            >
              {{ removingKeyIndex === item.index ? 'Retrait…' : 'Retirer' }}
            </Button>
          </div>
        </div>
        <p v-else class="rounded-md border border-border/70 px-3 py-2 text-xs text-muted-foreground">
          {{ geminiPoolError ? `Impossible de lire le pool (${geminiPoolError}).` : (geminiPoolLoading ? 'Chargement du pool…' : 'Aucune clé Gemini active dans le pool.') }}
        </p>

        <form class="flex flex-wrap items-center gap-2" @submit.prevent="addGeminiKey">
          <Input
            v-model="newGeminiKey"
            type="password"
            autocomplete="off"
            class="h-8 min-w-[220px] flex-1 font-mono text-xs"
            placeholder="Nouvelle clé API Gemini (AQ.… ou AIza…)"
            :disabled="addingKey"
          />
          <Button
            type="submit"
            variant="outline"
            size="sm"
            class="h-8 text-xs"
            :disabled="addingKey || !newGeminiKey.trim()"
          >
            {{ addingKey ? 'Ajout…' : 'Ajouter' }}
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            class="h-8 text-xs"
            :disabled="poolTesting || geminiKeyPool.length === 0"
            @click="testGeminiPool"
          >
            <RefreshCwIcon class="size-3" :class="poolTesting ? 'animate-spin' : ''" />
            {{ poolTesting ? 'Test…' : 'Tester le pool' }}
          </Button>
        </form>
        <p v-if="poolTestResult" class="text-xs" :class="poolTestResult.ok ? 'text-emerald-400' : 'text-destructive'">
          {{ poolTestResult.ok ? `OK · ${poolTestResult.latencyMs} ms · ${poolTestResult.model || 'gemini-3.5-flash-lite'}` : poolTestResult.error }}
        </p>
      </section>

      <!-- Jeton d'authentification daemon (localStorage) -->
      <section class="space-y-2 border-t border-border/60 pt-4">
        <div class="flex flex-wrap items-end gap-2">
          <div class="min-w-[220px] flex-1 space-y-1">
            <Label class="text-[11px] text-muted-foreground">Token API daemon (stocké localement)</Label>
            <Input
              v-model="daemonTokenInput"
              type="password"
              class="h-8 font-mono text-xs"
              placeholder="planque_daemon_token…"
            />
          </div>
          <Button variant="outline" size="sm" class="h-8 text-xs" @click="saveDaemonToken">
            Enregistrer
          </Button>
          <Button v-if="daemonTokenInput" variant="ghost" size="sm" class="h-8 text-xs text-muted-foreground" @click="clearDaemonToken">
            Effacer
          </Button>
        </div>
      </section>

      <div class="divide-y divide-border/60 border-y border-border/60">
      <!-- qoe.fi -->
      <details class="group py-3">
        <summary class="flex cursor-pointer list-none items-center justify-between gap-3">
          <span class="inline-flex items-center gap-1.5 text-xs font-medium">
            <ChevronRightIcon class="size-3.5 text-muted-foreground transition-transform group-open:rotate-90" />
            qoe.fi
          </span>
          <span class="inline-flex items-center gap-1.5 text-[11px]" :class="qoeMock ? 'text-warning' : 'text-emerald-400'">
            <span class="size-1.5 rounded-full" :class="qoeMock ? 'bg-warning' : 'bg-emerald-500'"></span>
            {{ qoeMock ? 'Mode test' : 'Branché' }}
          </span>
        </summary>
        <div class="mt-3 space-y-3 pl-5">
          <div class="grid gap-3 sm:grid-cols-2">
            <div class="space-y-1">
              <Label class="text-[11px] text-muted-foreground">Clé API</Label>
              <Input type="password" class="h-8 text-xs" :model-value="store.secrets.qoeApiKey" @update:model-value="(v) => { store.secrets.qoeApiKey = String(v); store.markDirty() }" />
            </div>
            <div class="space-y-1">
              <Label class="text-[11px] text-muted-foreground">ID de publication</Label>
              <Input class="h-8 text-xs" :model-value="store.secrets.qoePublicationId" @update:model-value="(v) => { store.secrets.qoePublicationId = String(v); store.markDirty() }" />
            </div>
          </div>
          <div class="space-y-1">
            <Label class="text-[11px] text-muted-foreground">Base URL</Label>
            <Input class="h-8 font-mono text-xs" :model-value="store.secrets.qoeBaseUrl" @update:model-value="(v) => { store.secrets.qoeBaseUrl = String(v); store.markDirty() }" />
          </div>
        </div>
      </details>

      <!-- Vertex AI -->
      <details class="group py-3">
        <summary class="flex cursor-pointer list-none items-center justify-between gap-3">
          <span class="inline-flex items-center gap-1.5 text-xs font-medium">
            <ChevronRightIcon class="size-3.5 text-muted-foreground transition-transform group-open:rotate-90" />
            Vertex AI (principal)
          </span>
          <span class="inline-flex items-center gap-1.5 text-[11px]" :class="vertexConfigured ? 'text-emerald-400' : 'text-muted-foreground'">
            <span class="size-1.5 rounded-full" :class="vertexConfigured ? 'bg-emerald-500' : 'bg-border'"></span>
            {{ vertexConfigured ? 'Configuré' : 'Inactif' }}
          </span>
        </summary>
        <div class="mt-3 space-y-3 pl-5">
          <div class="space-y-1">
            <Label class="text-[11px] text-muted-foreground">JSON compte de service</Label>
            <Textarea
              :rows="4"
              class="font-mono text-xs"
              :model-value="vertexShown ? store.secrets.vertexServiceAccount : (vertexConfigured ? '•••••••• (cliquer pour éditer)' : '')"
              @focus="vertexShown = true"
              @blur="vertexShown = false"
              @update:model-value="(v) => { store.secrets.vertexServiceAccount = String(v).trim(); store.markDirty() }"
              placeholder='{ "type": "service_account", ... }'
            />
          </div>
          <div class="flex flex-wrap items-end justify-between gap-3">
            <div class="space-y-1">
              <Label class="text-[11px] text-muted-foreground">Région</Label>
              <Input class="h-8 w-40 text-xs" placeholder="global" :model-value="store.secrets.vertexRegion" @update:model-value="(v) => { store.secrets.vertexRegion = String(v).trim() || 'global'; store.markDirty() }" />
            </div>
            <Button variant="outline" size="sm" class="h-8 text-xs" :disabled="vertexTesting || !vertexConfigured" @click="testVertex">
              {{ vertexTesting ? 'Test…' : 'Tester' }}
            </Button>
          </div>
          <p v-if="vertexResult" class="text-xs" :class="vertexResult.ok ? 'text-emerald-400' : 'text-destructive'">
            {{ vertexResult.ok ? `OK · ${vertexResult.latencyMs} ms · ${vertexResult.model}` : vertexResult.error }}
          </p>
        </div>
      </details>

      <!-- Gemini API -->
      <details class="group py-3">
        <summary class="flex cursor-pointer list-none items-center justify-between gap-3">
          <span class="inline-flex items-center gap-1.5 text-xs font-medium">
            <ChevronRightIcon class="size-3.5 text-muted-foreground transition-transform group-open:rotate-90" />
            Gemini API (repli)
          </span>
          <span class="inline-flex items-center gap-1.5 text-[11px]" :class="geminiConfigured ? 'text-warning' : 'text-muted-foreground'">
            <span class="size-1.5 rounded-full" :class="geminiConfigured ? 'bg-warning' : 'bg-border'"></span>
            {{ geminiConfigured ? 'Configuré' : 'Inactif' }}
          </span>
        </summary>
        <div class="mt-3 space-y-3 pl-5">
          <div class="flex flex-wrap items-end gap-2">
            <div class="flex-1 min-w-[200px] space-y-1">
              <Label class="text-[11px] text-muted-foreground">Clé API Gemini</Label>
              <Input type="password" class="h-8 text-xs" placeholder="AIza…" :model-value="store.secrets.geminiApiKey" @update:model-value="(v) => { store.secrets.geminiApiKey = String(v).trim(); store.markDirty() }" />
            </div>
            <Button variant="outline" size="sm" class="h-8 text-xs" :disabled="geminiTesting || !geminiConfigured" @click="testGeminiKey">
              {{ geminiTesting ? 'Test…' : 'Tester' }}
            </Button>
          </div>
          <p v-if="geminiResult" class="text-xs" :class="geminiResult.ok ? 'text-emerald-400' : 'text-destructive'">
            {{ geminiResult.ok ? `OK · ${geminiResult.latencyMs} ms · ${geminiResult.model}` : geminiResult.error }}
          </p>
        </div>
      </details>

      <!-- Google Images -->
      <details class="group py-3">
        <summary class="flex cursor-pointer list-none items-center justify-between gap-3">
          <span class="inline-flex items-center gap-1.5 text-xs font-medium">
            <ChevronRightIcon class="size-3.5 text-muted-foreground transition-transform group-open:rotate-90" />
            Google Images (optionnel)
          </span>
          <span class="inline-flex items-center gap-1.5 text-[11px]" :class="cseConfigured ? 'text-emerald-400' : 'text-muted-foreground'">
            <span class="size-1.5 rounded-full" :class="cseConfigured ? 'bg-emerald-500' : 'bg-border'"></span>
            {{ cseConfigured ? 'Actif' : 'Wikimedia' }}
          </span>
        </summary>
        <div class="mt-3 grid gap-3 sm:grid-cols-2 pl-5">
          <div class="space-y-1">
            <Label class="text-[11px] text-muted-foreground">Clé API CSE</Label>
            <Input type="password" class="h-8 text-xs" placeholder="AIza…" :model-value="store.secrets.googleCseApiKey" @update:model-value="(v) => { store.secrets.googleCseApiKey = String(v).trim(); store.markDirty() }" />
          </div>
          <div class="space-y-1">
            <Label class="text-[11px] text-muted-foreground">ID moteur (cx)</Label>
            <Input class="h-8 text-xs" :model-value="store.secrets.googleCseId" @update:model-value="(v) => { store.secrets.googleCseId = String(v).trim(); store.markDirty() }" />
          </div>
        </div>
      </details>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ChevronRightIcon, PlayIcon, RefreshCwIcon } from '@lucide/vue'
import { useConfigStore } from '../stores/config'
import { useSystemStore } from '../stores/system'
import { useAuthStore } from '../stores/auth'
import { api, getStoredDaemonToken, setDaemonToken } from '../lib/api'
import { CASCADE_MODELS, formatPTResetCountdown, isSlotCoolingDown, quotaPct, type QuotaKeyRow, type QuotaModelSlot } from '../lib/quotas'
import { Button } from '../components/ui/button'
import DaemonErrorsPanel from '../components/DaemonErrorsPanel.vue'
import { Input } from '../components/ui/input'
import { Label } from '../components/ui/label'
import { Progress } from '../components/ui/progress'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select'
import { Switch } from '../components/ui/switch'
import { Textarea } from '../components/ui/textarea'
import { toast } from 'vue-sonner'

const store = useConfigStore()
const system = useSystemStore()
const auth = useAuthStore()
const activeTab = ref<'general' | 'keys'>('general')
const daemonTokenInput = ref(getStoredDaemonToken())

onMounted(() => {
  system.fetchHealth()
  system.fetchQuotas()
  system.fetchErrors()
  fetchGeminiKeyPool()
})

const resetCountdown = computed(() => formatPTResetCountdown(system.quotas?.resetAtPT ?? null))
const quotaColumns = computed(() => {
  const q = system.quotas
  const catalog = q?.models?.length ? q.models : CASCADE_MODELS
  const known = new Map(catalog.map((m) => [m.id, m.label]))
  if (!q) return catalog.map((m) => ({ id: m.id, label: m.label }))
  const cols: { id: string; label: string }[] = []
  const seen = new Set<string>()
  for (const m of catalog) {
    cols.push({ id: m.id, label: m.label })
    seen.add(m.id)
  }
  for (const k of q.keys) {
    for (const s of k.models) {
      const lower = s.model.toLowerCase()
      const matched = Array.from(known.keys()).find((id) => id === lower || lower.includes(id.replace('gemini-', '')))
      if (!matched && !seen.has(s.model)) {
        cols.push({ id: s.model, label: s.label })
        seen.add(s.model)
      }
    }
  }
  return cols
})

function slotFor(row: QuotaKeyRow, colId: string): QuotaModelSlot | undefined {
  const target = colId.toLowerCase()
  const needle = target.replace('gemini-', '')
  return row.models.find((m) => {
    const id = m.model.toLowerCase()
    return id === target || id.includes(needle)
  })
}

function slotStatusClass(slot: QuotaModelSlot): string {
  if (slot.exhausted) return 'text-destructive'
  if (isSlotCoolingDown(slot)) return 'text-warning'
  return 'text-foreground'
}

function slotBarClass(slot: QuotaModelSlot): string {
  if (slot.exhausted) return '[&>[data-slot=progress-indicator]]:bg-destructive'
  if (isSlotCoolingDown(slot) || quotaPct(slot.used, slot.limit) >= 80) return '[&>[data-slot=progress-indicator]]:bg-warning'
  return '[&>[data-slot=progress-indicator]]:bg-emerald-500'
}

function saveDaemonToken() {
  setDaemonToken(daemonTokenInput.value)
  toast.success('Token daemon enregistré localement')
  system.fetchHealth()
  system.fetchQuotas()
  system.fetchErrors()
  fetchGeminiKeyPool()
}

function clearDaemonToken() {
  daemonTokenInput.value = ''
  setDaemonToken('')
  toast.info('Token daemon effacé')
}

async function refresh() {
  await Promise.all([system.fetchHealth(), system.fetchQuotas(), system.fetchErrors(), fetchGeminiKeyPool()])
}
async function scan() {
  try {
    await system.triggerScan()
    await system.fetchHealth()
    toast.success('Scan lancé')
  } catch (err: any) {
    toast.error(err?.message || 'Robot injoignable')
  }
}

function dotClass(status: string): string {
  switch (status) {
    case 'ok': return 'bg-emerald-500'
    case 'warning': return 'bg-warning'
    case 'danger': return 'bg-destructive'
    default: return 'bg-border'
  }
}
function statusLabel(b: { status: string; lastRun?: string; errors?: number }): string {
  switch (b.status) {
    case 'ok': return 'OK · ' + relTime(b.lastRun ?? '')
    case 'warning': return `Échec (${b.errors ?? 1})`
    case 'danger': return `Panne (${b.errors ?? 3})`
    default: return 'Jamais exécuté'
  }
}

interface GeminiKeyPoolItem {
  index: number
  masked: string
  source: 'env' | 'secrets'
  removable: boolean
}

const geminiKeyPool = ref<GeminiKeyPoolItem[]>([])
const geminiPoolLoading = ref(false)
const geminiPoolError = ref<string | null>(null)
const newGeminiKey = ref('')
const addingKey = ref(false)
const removingKeyIndex = ref<number | null>(null)
const poolTesting = ref(false)
const poolTestResult = ref<{ ok: boolean; error?: string; latencyMs?: number; model?: string } | null>(null)

const poolCapacityLabel = computed(() => {
  const n = geminiKeyPool.value.length
  if (n === 0) return 'Aucune clé active · 0 article/jour (Helium → Hydrogen → 3.8 Flash)'
  const plural = n > 1 ? 's' : ''
  return `${n} clé${plural} active${plural} · ${n} × 60 articles/jour (Helium → Hydrogen → 3.8 Flash)`
})

async function extractApiError(res: Response): Promise<string> {
  try {
    const text = await res.text()
    if (!text) return `HTTP ${res.status}`
    const parsed = JSON.parse(text)
    if (typeof parsed?.error === 'string' && parsed.error) return parsed.error
    if (typeof parsed?.message === 'string' && parsed.message) return parsed.message
  } catch {
    // ignore parse failure
  }
  return `HTTP ${res.status}`
}

async function fetchGeminiKeyPool() {
  geminiPoolLoading.value = true
  geminiPoolError.value = null
  try {
    const res = await api('/api/secrets')
    if (!res.ok) throw new Error(await extractApiError(res))
    const data = await res.json()
    const raw = Array.isArray(data?.geminiKeyPool) ? data.geminiKeyPool : []
    geminiKeyPool.value = raw.filter(
      (k: any): k is GeminiKeyPoolItem =>
        typeof k?.index === 'number' &&
        typeof k?.masked === 'string' &&
        (k?.source === 'env' || k?.source === 'secrets') &&
        typeof k?.removable === 'boolean',
    )
  } catch (e: any) {
    geminiPoolError.value = e?.message || 'Erreur réseau'
  } finally {
    geminiPoolLoading.value = false
  }
}

async function addGeminiKey() {
  const key = newGeminiKey.value.trim()
  if (!key) return
  addingKey.value = true
  try {
    const res = await api('/api/secrets', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ addGeminiApiKey: key }),
    })
    if (!res.ok) throw new Error(await extractApiError(res))
    newGeminiKey.value = ''
    await Promise.all([fetchGeminiKeyPool(), system.fetchQuotas()])
    toast.success('Clé Gemini ajoutée au pool')
  } catch (e: any) {
    toast.error(e?.message || 'Clé refusée')
  } finally {
    addingKey.value = false
  }
}

async function removeGeminiKey(index: number) {
  removingKeyIndex.value = index
  try {
    const res = await api('/api/secrets', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ removeGeminiApiKeyIndex: index }),
    })
    if (!res.ok) throw new Error(await extractApiError(res))
    await Promise.all([fetchGeminiKeyPool(), system.fetchQuotas()])
    toast.success(`Clé #${index} retirée du pool`)
  } catch (e: any) {
    toast.error(e?.message || 'Impossible de retirer la clé')
  } finally {
    removingKeyIndex.value = null
  }
}

async function testGeminiPool() {
  poolTesting.value = true
  poolTestResult.value = null
  try {
    const res = await api('/api/gemini/test', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ model: 'gemini-3.5-flash-lite' }),
    })
    const data = await res.json()
    poolTestResult.value = data
    if (data?.ok) toast.success(`Pool OK · ${data.latencyMs} ms · ${data.model || 'gemini-3.5-flash-lite'}`)
    else toast.error(data?.error ?? 'Échec du test du pool')
  } catch (e: any) {
    poolTestResult.value = { ok: false, error: e?.message || String(e) }
    toast.error(poolTestResult.value.error ?? 'Échec du test du pool')
  } finally {
    poolTesting.value = false
  }
}

const geminiConfigured = computed(() => !!store.secrets.geminiApiKey)
const geminiTesting = ref(false)
const geminiResult = ref<{ ok: boolean; error?: string; latencyMs?: number; model?: string; reply?: string } | null>(null)
async function testGeminiKey() {
  geminiTesting.value = true
  geminiResult.value = null
  try {
    const res = await api('/api/gemini/test', { method: 'POST' })
    geminiResult.value = await res.json()
  } catch (e: any) {
    geminiResult.value = { ok: false, error: e?.message || String(e) }
  } finally {
    geminiTesting.value = false
  }
  if (geminiResult.value?.ok) toast.success(`OK · ${geminiResult.value.latencyMs} ms`)
  else toast.error(geminiResult.value?.error ?? 'Échec')
}

const vertexConfigured = computed(() => !!store.secrets.vertexServiceAccount)
const vertexShown = ref(false)
const cseConfigured = computed(() => !!store.secrets.googleCseApiKey && !!store.secrets.googleCseId)
const vertexTesting = ref(false)
const vertexResult = ref<{ ok: boolean; error?: string; latencyMs?: number; model?: string; project?: string; region?: string; reply?: string } | null>(null)
async function testVertex() {
  vertexTesting.value = true
  vertexResult.value = null
  try {
    const res = await api('/api/vertex/test', { method: 'POST' })
    vertexResult.value = await res.json()
  } catch (e: any) {
    vertexResult.value = { ok: false, error: e?.message || String(e) }
  } finally {
    vertexTesting.value = false
  }
  if (vertexResult.value?.ok) toast.success(`OK · ${vertexResult.value.latencyMs} ms`)
  else toast.error(vertexResult.value?.error ?? 'Échec')
}

const qoeMock = computed(() => system.daemon?.qoeMock ?? true)
const uptime = computed(() => (system.daemon ? humanize(system.daemon.uptimeSeconds) : 'n/d'))
const cycles = computed(() => (system.daemon ? String(system.daemon.cycleCount ?? 0) : 'n/d'))
const lastCycle = computed(() => (system.daemon?.lastCycleAt ? relTime(system.daemon.lastCycleAt) : 'jamais'))

function humanize(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds < 0) return '?'
  if (seconds < 60) return `${Math.floor(seconds)} s`
  const m = Math.floor(seconds / 60)
  if (m < 60) return `${m} min`
  const h = Math.floor(m / 60)
  if (h < 24) return `${h} h ${m % 60} min`
  return `${Math.floor(h / 24)} j ${h % 24} h`
}
function relTime(iso: string): string {
  if (!iso) return 'jamais'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime()) || d.getFullYear() < 1970) return 'jamais'
  const s = Math.max(0, Math.floor((Date.now() - d.getTime()) / 1000))
  if (s < 60) return 'à l’instant'
  if (s < 3600) return `il y a ${Math.floor(s / 60)} min`
  if (s < 86_400) return `il y a ${Math.floor(s / 3600)} h`
  return `il y a ${Math.floor(s / 86_400)} j`
}
</script>

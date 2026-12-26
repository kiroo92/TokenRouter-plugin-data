<template>
  <section class="space-y-3" aria-labelledby="invoice-members-heading">
    <h3 id="invoice-members-heading" class="text-sm font-semibold">
      {{ t('invoicing.members', { count: members.length }) }}
    </h3>
    <div class="flex gap-2">
      <input
        id="invoice-user-search"
        v-model="query"
        type="search"
        class="input min-w-0 flex-1"
        :placeholder="t('invoicing.searchUser')"
        :aria-label="t('invoicing.searchUser')"
        @input="results = null"
        @keydown.enter.prevent="search"
      />
      <button
        type="button"
        class="btn btn-secondary"
        :disabled="busy || !query.trim()"
        @click="search"
      >
        {{ busy ? t('common.loading') : t('common.search') }}
      </button>
    </div>
    <ul
      v-if="results?.length"
      class="divide-y divide-gray-200 rounded-control bg-surface px-3 dark:divide-dark-700"
    >
      <li
        v-for="user in results"
        :key="user.id"
        class="flex items-center justify-between gap-2 py-2 text-sm"
      >
        <span class="min-w-0 break-all">{{ user.email }} · ID {{ user.id }}</span>
        <button
          type="button"
          class="btn btn-secondary shrink-0"
          :disabled="members.includes(user.id)"
          @click="add(user)"
        >
          {{ members.includes(user.id) ? t('invoicing.added') : t('invoicing.add') }}
        </button>
      </li>
    </ul>
    <p v-else-if="results" class="input-hint" role="status">{{ t('invoicing.noUsers') }}</p>
    <p v-if="!members.length" class="input-hint" role="status">{{ t('invoicing.emptyList') }}</p>
    <div
      v-else
      class="overflow-hidden rounded-surface border border-gray-200 bg-surface dark:border-dark-700"
    >
      <table class="table w-full table-fixed text-left">
        <thead>
          <tr>
            <th class="w-24">{{ t('invoicing.userId') }}</th>
            <th>{{ t('invoicing.accountEmail') }}</th>
            <th class="w-24 text-right">{{ t('common.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="id in visibleMembers" :key="id">
            <td class="break-all tabular-nums">{{ id }}</td>
            <td class="break-all">{{ emails.get(id) ?? t('common.loading') }}</td>
            <td class="text-right">
              <button
                type="button"
                class="text-link"
                :aria-label="t('invoicing.removeUser', { id })"
                @click="remove(id)"
              >
                {{ t('invoicing.removeOrder') }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      <div
        v-if="pageCount > 1"
        class="flex items-center justify-end gap-3 border-t border-gray-200 p-2 text-sm dark:border-dark-700"
      >
        <button type="button" class="btn btn-secondary" :disabled="page === 1" @click="page--">{{
          t('invoicing.prev')
        }}</button>
        <span class="tabular-nums">{{ page }} / {{ pageCount }}</span>
        <button
          type="button"
          class="btn btn-secondary"
          :disabled="page === pageCount"
          @click="page++"
          >{{ t('invoicing.next') }}</button
        >
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AdminUser } from '@/api/admin/users.types'
import { useAppStore } from '@/stores/app'

// InvoiceAllowlist.vue edits the payment settings draft using authenticated
// account IDs. The administrator searches by email or exact ID and confirms a
// matching account before adding it. Only IDs leave the editor, so changing an
// address does not transfer permission to a different buyer.
//
// The table resolves addresses only for its current page. A missing account or
// failed lookup leaves the saved ID visible and removable. Labels never replace
// membership: switching pages, editing the search or discarding a settings draft
// cannot turn an incomplete directory response into an empty permission list.

// Member identifies only the fields needed to confirm a directory selection.
type Member = Pick<AdminUser, 'id' | 'email'>

// The parent owns membership and persists edits through the existing settings
// save bar. Search results and display addresses belong only to this editor.
const members = defineModel<number[]>({ required: true })
const { t } = useI18n()
const app = useAppStore()
const query = ref('')
const results = ref<Member[] | null>(null)
const busy = ref(false)
const emails = ref(new Map<number, string>())

// Bound directory lookups to one short table page, including after a draft
// reload shrinks the list and invalidates the previously selected page.
const pageSize = 8
const page = ref(1)
const pageCount = computed(() => Math.max(1, Math.ceil(members.value.length / pageSize)))
const visibleMembers = computed(() =>
  members.value.slice((page.value - 1) * pageSize, page.value * pageSize),
)
watch(pageCount, (count) => {
  page.value = Math.min(page.value, count)
})
watch(
  visibleMembers,
  (ids) => {
    for (const id of ids) {
      if (emails.value.has(id)) continue
      // Mark pending identities before fetching so page changes cannot issue
      // duplicate reads. Each response updates only the address for its own ID.
      emails.value.set(id, t('common.loading'))
      void adminAPI.users
        .getById(id)
        .then((user) => {
          emails.value.set(id, user.email)
        })
        .catch(() => {
          // Keep a failed lookup removable by ID instead of silently revoking
          // access when the administrator saves unrelated settings.
          emails.value.set(id, '—')
        })
    }
  },
  { immediate: true },
)

// search resolves one numeric identity or a page of email matches. The busy
// guard serializes searches; results for text edited during the request are
// ignored so only candidates matching the visible query can be selected.
async function search() {
  const term = query.value.trim()
  if (!term || busy.value) return
  busy.value = true
  results.value = null
  try {
    const users = /^[0-9]+$/.test(term)
      ? [await adminAPI.users.getById(Number(term))]
      : (await adminAPI.users.list(1, 10, { search: term, include_subscriptions: false })).items
    if (query.value.trim() === term) results.value = users.map(({ id, email }) => ({ id, email }))
  } catch {
    if (query.value.trim() === term) app.showError(t('invoicing.lookupFailed'))
  } finally {
    busy.value = false
  }
}

// add places a confirmed account at the front of the membership draft.
function add(user: Member) {
  if (members.value.includes(user.id)) return
  emails.value.set(user.id, user.email)
  members.value = [user.id, ...members.value]
  page.value = 1
  query.value = ''
  results.value = null
}

// remove revokes one draft grant without changing the restriction switch.
function remove(id: number) {
  members.value = members.value.filter((member) => member !== id)
}
</script>

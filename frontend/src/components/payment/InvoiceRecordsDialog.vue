<template>
  <BaseDialog :show="show" :title="t('invoicing.records')" width="wide" @close="emit('close')">
    <InvoiceRecordsPanel v-if="show" />
  </BaseDialog>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import InvoiceRecordsPanel from './InvoiceRecordsPanel.vue'

// InvoiceRecordsDialog.vue opens buyer invoice history in the shared dialog shell.
// The record panel owns authenticated queries and downloads; mounting it only
// while shown invalidates pending reads when the buyer closes this dialog.

// props and emit retain parent ownership of visibility and dismissal; the panel
// has no administrator mode here because management uses its dedicated routed page.
defineProps<{ show: boolean /* Parent-owned history dialog visibility. */ }>()
const emit = defineEmits<{ close: [] /* Request parent history dismissal. */ }>()
const { t } = useI18n()
</script>

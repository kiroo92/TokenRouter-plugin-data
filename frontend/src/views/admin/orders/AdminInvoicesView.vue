<template>
  <AppLayout>
    <InvoiceRecordsPanel admin />
  </AppLayout>
</template>

<script setup lang="ts">
import AppLayout from '@/components/layout/AppLayout.vue'
import InvoiceRecordsPanel from '@/components/payment/InvoiceRecordsPanel.vue'

// AdminInvoicesView.vue provides the dedicated administrator invoice destination.
// The route applies administrator and payment guards, while the shared record
// panel loads requests, protects file downloads and handles reviewed document issuance.
</script>

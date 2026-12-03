<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { AuthFormField, FormSubmitEvent } from '@nuxt/ui'
import { api, me, ApiError } from '../api'

const router = useRouter()
const route = useRoute()
const error = ref<string | null>(null)
const loading = ref(false)

const fields: AuthFormField[] = [
  { name: 'username', type: 'text', label: 'Username', placeholder: 'ayse', required: true },
  { name: 'password', type: 'password', label: 'Password', required: true },
]

async function onSubmit(e: FormSubmitEvent<{ username: string; password: string }>) {
  error.value = null
  loading.value = true
  try {
    me.value = await api.login(e.data.username, e.data.password)
    const next = typeof route.query.next === 'string' && route.query.next.startsWith('/') ? route.query.next : '/'
    await router.push(next)
  } catch (err) {
    error.value = err instanceof ApiError && err.status === 401 ? 'Wrong username or password' : 'Sign-in failed, please try again'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="min-h-dvh flex items-center justify-center p-4 bg-elevated/40">
    <UPageCard class="w-full max-w-sm">
      <UAuthForm
        title="Smart Campaign Composer"
        description="Sign in to create a campaign"
        icon="i-lucide-megaphone"
        :fields="fields"
        :loading="loading"
        :submit="{ label: 'Sign in', block: true }"
        @submit="onSubmit"
      >
        <template #validation>
          <UAlert v-if="error" color="error" variant="subtle" icon="i-lucide-circle-alert" :title="error" />
        </template>
      </UAuthForm>
    </UPageCard>
  </div>
</template>

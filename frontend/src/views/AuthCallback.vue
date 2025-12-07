<script setup>
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Loader2 } from 'lucide-vue-next'

const router = useRouter()

onMounted(() => {
  const params = new URLSearchParams(window.location.search)
  const email = params.get('email')
  const token = params.get('token')
  
  if (email && token) {
    localStorage.setItem('user_email', email)
    localStorage.setItem('session_token', token)
    router.push('/chat')
  } else {
    router.push('/')
  }
})
</script>

<template>
  <div class="min-h-screen w-full flex flex-col items-center justify-center bg-background text-foreground gap-4">
    <Loader2 class="h-10 w-10 animate-spin text-primary" />
    <p class="text-muted-foreground animate-pulse">Authenticating...</p>
  </div>
</template>

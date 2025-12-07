<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import axios from 'axios'
import Button from '@/components/ui/button/Button.vue'
import Input from '@/components/ui/input/Input.vue'
import Card from '@/components/ui/card/Card.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import { Loader2 } from 'lucide-vue-next'

const router = useRouter()
const API_URL = 'http://localhost:8080'

const email = ref('')
const otp = ref('')
const step = ref(1) // 1: Input Email, 2: Input OTP
const status = ref('')
const loading = ref(false)

const loginWithGoogle = () => {
  window.location.href = `${API_URL}/auth/google/login`
}

const requestOTP = async () => {
  if (!email.value) return
  loading.value = true
  try {
    status.value = "Requesting OTP..."
    await axios.get(`${API_URL}/auth/request-otp?email=${email.value}`)
    step.value = 2
    status.value = "OTP sent! Check server logs (Mock Mode)."
  } catch (err) {
    status.value = err.response?.data?.message || "Error requesting OTP"
    console.error(err)
  } finally {
    loading.value = false
  }
}

const verifyOTP = async () => {
  if (!otp.value) return
  loading.value = true
  try {
    status.value = "Verifying..."
    const response = await axios.post(`${API_URL}/auth/verify-otp`, {
      email: email.value,
      code: otp.value
    })
    
    // Login Success
    const data = response.data.data
    localStorage.setItem('user_email', data.email)
    localStorage.setItem('session_token', data.token)
    router.push('/chat')
  } catch (err) {
    status.value = err.response?.data?.message || "Invalid OTP"
    console.error(err)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="flex min-h-screen w-full items-center justify-center bg-background px-4">
    <div class="absolute right-4 top-4">
      <ThemeToggle />
    </div>

    <Card class="w-full max-w-md p-8 space-y-8">
      <div class="space-y-2 text-center">
        <h1 class="text-3xl font-bold tracking-tight">Welcome Back</h1>
        <p class="text-sm text-muted-foreground">Sign in to your account to continue</p>
      </div>

      <div class="space-y-4">
        <Button variant="outline" class="w-full" @click="loginWithGoogle">
          <svg class="mr-2 h-4 w-4" aria-hidden="true" focusable="false" data-prefix="fab" data-icon="google" role="img" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 488 512"><path fill="currentColor" d="M488 261.8C488 403.3 391.1 504 248 504 110.8 504 0 393.2 0 256S110.8 8 248 8c66.8 0 123 24.5 166.3 64.9l-67.5 64.9C258.5 52.6 94.3 116.6 94.3 256c0 86.5 69.1 156.6 153.7 156.6 98.2 0 135-70.4 140.8-106.9H248v-85.3h236.1c2.3 12.7 3.9 24.9 3.9 41.4z"></path></svg>
          Sign in with Google
        </Button>
      </div>

      <div class="relative">
        <div class="absolute inset-0 flex items-center">
          <span class="w-full border-t" />
        </div>
        <div class="relative flex justify-center text-xs uppercase">
          <span class="bg-background px-2 text-muted-foreground">Or continue with email</span>
        </div>
      </div>

      <div class="space-y-4">
        <div v-if="step === 1" class="space-y-4">
          <div class="space-y-2">
            <label class="text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70" for="email">Email</label>
            <Input id="email" v-model="email" type="email" placeholder="name@example.com" />
          </div>
          <Button class="w-full" @click="requestOTP" :disabled="loading">
            <Loader2 v-if="loading" class="mr-2 h-4 w-4 animate-spin" />
            <span v-else>Send Code</span>
          </Button>
        </div>

        <div v-else class="space-y-4">
           <div class="space-y-2">
            <div class="flex items-center justify-between">
                <label class="text-sm font-medium leading-none" for="otp">OTP Code</label>
                 <button @click="step = 1" class="text-xs text-primary hover:underline">Change Email</button>
            </div>
            <p class="text-xs text-muted-foreground">Code sent to {{ email }}</p>
            <Input id="otp" v-model="otp" type="text" placeholder="123456" class="text-center tracking-widest text-lg" />
          </div>
          <Button class="w-full" @click="verifyOTP" :disabled="loading">
             <Loader2 v-if="loading" class="mr-2 h-4 w-4 animate-spin" />
             <span v-else>Verify & Login</span>
          </Button>
        </div>
        
        <p v-if="status" class="text-center text-sm text-muted-foreground animate-pulse">{{ status }}</p>
      </div>
    </Card>
  </div>
</template>

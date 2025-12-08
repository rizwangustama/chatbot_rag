<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import axios from 'axios'
import Button from '@/components/ui/button/Button.vue'
import Input from '@/components/ui/input/Input.vue'
import Card from '@/components/ui/card/Card.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import { Loader2 } from 'lucide-vue-next'
import Logo from '@/assets/logo.png'
import LogoDark from '@/assets/logo-dark.png'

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
    <div class="absolute right-6 top-6">
      <ThemeToggle />
    </div>

    <!-- Gemini Style Card: Minimal, Borderless/Subtle, Clean -->
    <Card class="w-full max-w-md p-10 space-y-10 border-none shadow-none bg-transparent sm:bg-card sm:shadow-sm sm:border sm:border-border/50 rounded-2xl">
      <div class="space-y-3 text-center flex flex-col items-center">
         <!-- Robot Logo -->
        <div class="relative group cursor-pointer mb-2">
           <img :src="Logo" class="w-40 block dark:hidden" alt="Gemini Logo" />
           <img :src="LogoDark" class="w-40 hidden dark:block" alt="Gemini Logo" />
        </div>

        <!-- Gemini Gradient Title -->
        <h1 class="text-4xl font-normal tracking-tight text-foreground pb-1">Welcome</h1>
        <p class="text-base text-muted-foreground">Sign in to continue</p>
      </div>

      <div class="space-y-4">
        <Button variant="outline" class="w-full h-12 rounded-full border-border/60 hover:bg-accent hover:border-border/80 text-foreground font-normal relative" @click="loginWithGoogle">
          <svg class="mr-3 h-5 w-5 absolute left-6" aria-hidden="true" focusable="false" data-prefix="fab" data-icon="google" role="img" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 488 512"><path fill="currentColor" d="M488 261.8C488 403.3 391.1 504 248 504 110.8 504 0 393.2 0 256S110.8 8 248 8c66.8 0 123 24.5 166.3 64.9l-67.5 64.9C258.5 52.6 94.3 116.6 94.3 256c0 86.5 69.1 156.6 153.7 156.6 98.2 0 135-70.4 140.8-106.9H248v-85.3h236.1c2.3 12.7 3.9 24.9 3.9 41.4z"></path></svg>
          <span class="flex-1">Sign in with Google</span>
        </Button>
      </div>

      <div class="relative py-2">
        <div class="absolute inset-0 flex items-center">
          <span class="w-full border-t border-border/40" />
        </div>
        <div class="relative flex justify-center text-xs uppercase">
          <span class="bg-card px-2 text-muted-foreground font-medium tracking-wide">Or with email</span>
        </div>
      </div>

      <div class="space-y-6">
        <div v-if="step === 1" class="space-y-4">
          <div class="space-y-2">
            <!-- Floating Label Style Input (Simulated with placeholder for now to keep simple) -->
            <Input 
                id="email" 
                v-model="email" 
                type="email" 
                placeholder="Email address" 
                class="h-12 px-6 rounded-lg border-border/60 bg-transparent focus-visible:ring-2 focus-visible:ring-primary/50 text-base"
             />
          </div>
          <div class="flex justify-end">
             <Button class="rounded-full px-8 h-12 font-medium" @click="requestOTP" :disabled="loading">
                <Loader2 v-if="loading" class="mr-2 h-4 w-4 animate-spin" />
                <span v-else>Next</span>
            </Button>
          </div>
        </div>

        <div v-else class="space-y-6">
           <div class="space-y-2 text-center">
             <p class="text-sm text-muted-foreground">Enter the code sent to <span class="font-medium text-foreground">{{ email }}</span></p>
             <button @click="step = 1" class="text-xs text-primary hover:underline">Change Email</button>
           </div>

           <div class="flex justify-center">
                <Input 
                    id="otp" 
                    v-model="otp" 
                    type="text" 
                    placeholder="• • • • • •" 
                    class="h-12 w-48 text-center text-2xl tracking-[0.5em] rounded-lg border-border/60 bg-transparent focus-visible:ring-2 focus-visible:ring-primary/50 font-mono" 
                />
           </div>

           <div class="flex flex-col gap-3">
              <Button class="w-full h-12 rounded-full font-medium" @click="verifyOTP" :disabled="loading">
                 <Loader2 v-if="loading" class="mr-2 h-4 w-4 animate-spin" />
                 <span v-else>Verify</span>
              </Button>
           </div>
        </div>
        
        <p v-if="status" class="text-center text-sm text-red-500 animate-pulse">{{ status }}</p>
      </div>
    </Card>

    <div class="absolute bottom-6 text-xs text-muted-foreground flex gap-4">
        <a href="#" class="hover:underline">Privacy</a>
        <a href="#" class="hover:underline">Terms</a>
        <a href="#" class="hover:underline">Help</a>
    </div>
  </div>
</template>

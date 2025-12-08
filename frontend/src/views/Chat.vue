<script setup>
import { ref, nextTick, onMounted, computed } from 'vue'
import axios from 'axios'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import hljs from 'highlight.js'
import 'highlight.js/styles/github-dark.css'
import { useRouter } from 'vue-router'
import { Bot, User, Send, Upload, LogOut, MessageSquare, Plus, Trash2, Loader2 } from 'lucide-vue-next'

import Button from '@/components/ui/button/Button.vue'
import Input from '@/components/ui/input/Input.vue'
import Card from '@/components/ui/card/Card.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import Logo from '@/assets/logo.png'
import LogoDark from '@/assets/logo-dark.png'
import { cn } from '@/lib/utils'

const router = useRouter()
const userEmail = ref(localStorage.getItem('user_email') || '')
const sessionToken = localStorage.getItem('session_token') || ''

// Session Management
const sessions = ref([])
const currentSessionId = ref(null)
const messages = ref([])
const userInput = ref('')
const loading = ref(false)
const uploadStatus = ref('')
const chatBoxRef = ref(null)
const fileInput = ref(null)

const API_URL = 'http://localhost:8080'

const canCreateNewSession = computed(() => sessions.value.length < 5)

const logout = () => {
    localStorage.removeItem('user_email')
    localStorage.removeItem('session_token')
    router.push('/')
}

const loadSessions = async () => {
  try {
    const response = await axios.get(`${API_URL}/chat/sessions`, {
      headers: { 'Authorization': `Bearer ${sessionToken}` }
    })
    if (response.data.status && response.data.data) {
      const previousSessionId = currentSessionId.value
      sessions.value = response.data.data
      
      // Only auto-select if no current session
      if (!previousSessionId) {
        if (sessions.value.length > 0) {
          switchSession(sessions.value[0].ID)
        } else {
          createNewSession()
        }
      }
      // If we had a session, keep it selected (just refresh the list)
    }
  } catch (error) {
    console.error("Failed to load sessions", error)
    if (error.response && error.response.status === 401) {
        logout()
    }
  }
}

const createNewSession = async () => {
  if (!canCreateNewSession.value) {
    alert("Maximum 5 sessions allowed. Please delete an old session first.")
    return
  }

  try {
    const title = `Chat ${sessions.value.length + 1}`
    const response = await axios.post(`${API_URL}/chat/session/new`, 
      { title },
      { headers: { 'Authorization': `Bearer ${sessionToken}` } }
    )
    if (response.data.status && response.data.data) {
      await loadSessions()
      switchSession(response.data.data.ID)
    }
  } catch (error) {
    console.error("Failed to create session", error)
    alert(error.response?.data?.message || "Failed to create session")
  }
}

const switchSession = async (sessionId) => {
  currentSessionId.value = sessionId
  await loadSessionMessages(sessionId)
}

const deleteSession = async (sessionId, event) => {
  event.stopPropagation()
  
  if (!confirm("Delete this chat session?")) return

  try {
    await axios.delete(`${API_URL}/chat/session/delete`, {
      data: { session_id: sessionId },
      headers: { 'Authorization': `Bearer ${sessionToken}` }
    })
    
    // If deleted current session, switch to another
    if (currentSessionId.value === sessionId) {
      currentSessionId.value = null
      messages.value = []
    }
    
    await loadSessions()
  } catch (error) {
    console.error("Failed to delete session", error)
    alert("Failed to delete session")
  }
}

const loadSessionMessages = async (sessionId) => {
  try {
    const response = await axios.get(`${API_URL}/chat/session/messages`, {
      params: { session_id: sessionId },
      headers: { 'Authorization': `Bearer ${sessionToken}` }
    })
    if (response.data.status && response.data.data) {
      messages.value = response.data.data.map(msg => ({
        text: msg.Content,
        isBot: msg.Role === 'bot'
      }))
      nextTick(() => {
        scrollToBottom()
        renderMath()
        hljs.highlightAll()
      })
    }
  } catch (error) {
    console.error("Failed to load messages", error)
    messages.value = []
  }
}

const triggerFileUpload = () => {
  fileInput.value.click()
}

const uploadPDF = async (e) => {
  const file = e.target.files[0]
  if (!file) return

  if (!currentSessionId.value) {
    alert("Please select or create a chat session first")
    return
  }

  const formData = new FormData()
  formData.append('file', file)
  formData.append('session_id', currentSessionId.value)
  uploadStatus.value = "Uploading..."
  
  try {
    const response = await axios.post(`${API_URL}/upload`, formData, {
      headers: { 
          'Content-Type': 'multipart/form-data',
          'Authorization': `Bearer ${sessionToken}` 
      }
    })
    uploadStatus.value = "PDF Ready"
    messages.value.push({ text: `File "${file.name}" uploaded successfully for this session.`, isBot: true })
  } catch (error) {
    console.error(error)
    uploadStatus.value = "Error"
    if (error.response && error.response.status === 401) {
        alert("Session expired")
        logout()
    } else {
        alert(error.response?.data?.message || "Upload failed")
    }
  }
}

const sendMessage = async () => {
  const text = userInput.value.trim()
  if (!text || !currentSessionId.value) return
  
  const isFirstMessage = messages.value.length === 0
  
  addMessage(text, false)
  userInput.value = ''
  loading.value = true
  
  try {
    const response = await axios.post(`${API_URL}/chat`, 
      { query: text, session_id: currentSessionId.value }, 
      { headers: { 'Authorization': `Bearer ${sessionToken}` } }
    )
    loading.value = false
    addMessage(response.data.data.answer, true)
    
    // Refresh sessions if this was the first message (title auto-updated)
    if (isFirstMessage) {
      loadSessions()
    }
  } catch (error) {
    loading.value = false
    if (error.response && error.response.status === 401) {
        alert("Session expired")
        logout()
    } else {
        const errorMsg = error.response?.data?.message || "Sorry, something went wrong."
        addMessage(errorMsg, true)
    }
  }
}

const addMessage = (text, isBot) => {
  messages.value.push({ text, isBot })
  nextTick(() => {
    scrollToBottom()
    renderMath()
    hljs.highlightAll()
  })
}

const parseMarkdown = (text) => {
  const rawHtml = marked.parse(text)
  return DOMPurify.sanitize(rawHtml)
}

const scrollToBottom = () => {
  if (chatBoxRef.value) {
    chatBoxRef.value.scrollTop = chatBoxRef.value.scrollHeight
  }
}

const renderMath = () => {
  if (window.MathJax) {
    window.MathJax.typesetPromise().catch((err) => console.log('MathJax error:', err))
  }
}

const handleKeyPress = (e) => {
  if (e.key === 'Enter') sendMessage()
}

onMounted(() => {
  if (!userEmail.value) {
      router.push('/')
      return
  }
  
  loadSessions()
})
</script>

<template>
  <div class="flex h-screen w-full overflow-hidden bg-background box-border font-sans">
    <!-- Sidebar - Gemini Minimal Style -->
    <aside class="w-72 bg-muted/30 flex flex-col transition-all duration-300 hidden md:flex border-r border-border/50">
      <div class="p-6 flex justify-center items-center">
       <img :src="Logo" class="w-24 block dark:hidden" alt="Gemini Logo" />
       <img :src="LogoDark" class="w-24 hidden dark:block" alt="Gemini Logo" />
      </div>
      
      <div class="px-4 pb-2">
        <Button 
            class="w-full justify-start gap-4 h-12 rounded-full bg-accent hover:bg-accent/80 text-foreground shadow-sm hover:shadow transition-all border border-transparent hover:border-border/50"
            @click="createNewSession"
            :disabled="!canCreateNewSession"
        >
            <Plus class="h-5 w-5 text-muted-foreground" />
            <span class="text-sm font-medium">New chat</span>
        </Button>
      </div>
      
      <div class="flex-1 overflow-y-auto px-2 py-4 space-y-1">
        <p class="px-4 text-xs font-medium text-muted-foreground mb-2">Recent</p>

        <div v-for="session in sessions" :key="session.ID" 
            :class="cn(
                'group flex items-center gap-3 pl-3.5 pr-1 py-2 rounded-full transition-all cursor-pointer relative mb-1 min-w-0 max-w-full',
                currentSessionId === session.ID ? 'bg-primary/10 text-primary font-medium shadow-sm' : 'hover:bg-accent/50 text-muted-foreground hover:text-foreground'
            )" 
            @click="switchSession(session.ID)"
            :title="session.Title"
        >
          <div class="flex-1 text-sm truncate relative z-10 min-w-0">
             {{ session.Title }}
          </div>
          
          <div :class="cn(
              'absolute right-1 top-0 bottom-0 flex items-center z-20 transition-opacity duration-200',
              currentSessionId === session.ID ? '' : 'opacity-0 group-hover:opacity-100'
            )">
             <Button 
                variant="ghost" 
                size="icon"
                class="h-7 w-7 text-muted-foreground hover:text-destructive rounded-full"
                @click.stop="(e) => deleteSession(session.ID, e)"
                title="Delete"
            >
                <Trash2 class="h-4 w-4" />
            </Button>
          </div>
        </div>
        
        <p v-if="sessions.length === 0" class="text-xs text-muted-foreground text-center py-8 italic">
          No recent chats
        </p>
      </div>

      <div class="p-4 mt-auto">
        <div class="flex items-center gap-3 px-2 py-2 rounded-full hover:bg-accent/50 cursor-pointer mb-2">
          <div class="w-8 h-8 rounded-full bg-primary flex items-center justify-center text-xs font-bold text-primary-foreground">
            {{ userEmail.charAt(0).toUpperCase() }}
          </div>
          <div class="overflow-hidden flex-1">
            <p class="text-sm font-medium truncate">{{ userEmail }}</p>
          </div>
          <ThemeToggle />
        </div>
        
         <div class="flex items-center gap-2 text-xs text-muted-foreground px-4">
             <button @click="logout" class="hover:underline">Logout</button>
             <span>•</span>
             <span>Jakarta</span>
         </div>
      </div>
    </aside>

    <!-- Main Chat Area - Gemini Style -->
    <main class="flex-1 flex flex-col h-full relative bg-background">
      <!-- Mobile Header -->
      <header class="h-14 flex items-center justify-center px-4 z-10 md:hidden bg-background/80 backdrop-blur-sm sticky top-0 border-b border-border/40">
        <div class="flex items-center justify-center">
            <div class="relative w-8 h-8 bg-background/50 rounded-full flex items-center justify-center border border-border/50 shadow-sm">
                 <Bot class="w-5 h-5 text-primary" />
             </div>
        </div>
        
        <!-- Mobile Upload (Absolute Right) -->
         <Button variant="ghost" size="icon" @click="triggerFileUpload" class="absolute right-4">
            <Upload class="w-5 h-5" />
          </Button>
      </header>

      <!-- Chat Messages -->
      <div class="flex-1 overflow-y-auto scroll-smooth" ref="chatBoxRef">
        
        <!-- Welcome State -->
        <div v-if="messages.length === 0" class="h-full flex flex-col items-center justify-center p-8 space-y-8 animate-in fade-in duration-700">
             <div class="space-y-2 text-center">
                 <h1 class="text-4xl md:text-5xl font-medium tracking-tight bg-clip-text text-transparent bg-gradient-to-r from-blue-400 via-purple-500 to-red-400 pb-2">
                    Hello, {{ userEmail.split('@')[0] }}
                 </h1>
                 <p class="text-2xl text-muted-foreground/40 font-medium">How can I help you today?</p>
             </div>
             
             <!-- Suggestion Cards -->
             <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 w-full max-w-4xl">
                 <div class="p-4 rounded-xl bg-accent/30 hover:bg-accent/50 transition-colors cursor-pointer border border-border/20 space-y-2" @click="userInput='Summarize this PDF'; handleKeyPress({key:'Enter'})">
                     <p class="text-sm font-medium">Summarize PDF</p>
                     <p class="text-xs text-muted-foreground">Get a quick overview of a document</p>
                 </div>
                 <div class="p-4 rounded-xl bg-accent/30 hover:bg-accent/50 transition-colors cursor-pointer border border-border/20 space-y-2" @click="userInput='Explain the key concepts'; handleKeyPress({key:'Enter'})">
                     <p class="text-sm font-medium">Key Concepts</p>
                     <p class="text-xs text-muted-foreground">Extract main ideas from text</p>
                 </div>
             </div>
        </div>

        <div v-else class="max-w-3xl mx-auto py-8 px-4 space-y-8">
          <div 
            v-for="(msg, index) in messages" 
            :key="index" 
            class="group space-y-2"
          >
            <!-- User Message: Pill Shape, Right Aligned (or Left for Gemini is actually usually distinct, let's stick to Right for User clarity but minimal) -->
            <div v-if="!msg.isBot" class="flex justify-end">
                <div class="bg-secondary text-secondary-foreground px-5 py-3 rounded-[2rem] rounded-tr-sm max-w-[85%] text-base shadow-sm">
                   {{ msg.text }}
                </div>
            </div>

            <!-- Bot Message: No Bubble, Icon + Text -->
            <div v-else class="flex gap-4 items-start">
               <div class="w-8 h-8 rounded-full overflow-hidden shrink-0 mt-1 border border-border/40 flex items-center justify-center bg-accent/20">
                  <Bot class="w-5 h-5 text-primary" />
               </div>
               <div class="flex-1 space-y-2 overflow-hidden">
                   <div v-html="parseMarkdown(msg.text)" class="markdown-content text-foreground text-base leading-relaxed"></div>
                   
                   <!-- Message Actions -->
                   <div class="flex items-center gap-2 pt-1 opacity-0 group-hover:opacity-100 transition-opacity">
                       <Button variant="ghost" size="icon" class="h-8 w-8 rounded-full text-muted-foreground hover:text-foreground">
                           <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>
                       </Button>
                       <Button variant="ghost" size="icon" class="h-8 w-8 rounded-full text-muted-foreground hover:text-foreground">
                           <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7 10v12"/><path d="M15 5.88 14 10h5.83a2 2 0 0 1 1.92 2.56l-2.33 8A2 2 0 0 1 17.5 22H4a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2h2.76a2 2 0 0 0 1.79-1.11L12 2h0a3.13 3.13 0 0 1 3 3.88Z"/></svg>
                       </Button>
                   </div>
               </div>
            </div>
          </div>
          
          <div v-if="loading" class="flex gap-4 items-start">
             <div class="w-8 h-8 rounded-full overflow-hidden shrink-0 mt-1 animate-pulse">
                <Bot class="w-5 h-5 text-primary" />
             </div>
             <div class="flex items-center h-8">
                 <span class="w-2 h-2 bg-foreground/50 rounded-full animate-bounce mr-1"></span>
                 <span class="w-2 h-2 bg-foreground/50 rounded-full animate-bounce mr-1 delay-75"></span>
                 <span class="w-2 h-2 bg-foreground/50 rounded-full animate-bounce delay-150"></span>
             </div>
          </div>
        </div>
      </div>

      <!-- Input Area -->
      <div class="p-4 bg-background">
        <div class="max-w-3xl mx-auto relative group">
           <!-- Document Badge -->
           <div v-if="uploadStatus === 'PDF Ready'" class="absolute -top-10 left-4 bg-accent text-accent-foreground text-xs px-3 py-1.5 rounded-full flex items-center gap-2 shadow-sm border border-border/50 animate-in slide-in-from-bottom-2">
               <span class="w-2 h-2 rounded-full bg-green-500"></span>
               PDF Loaded
               <button @click="uploadStatus=''" class="ml-2 hover:text-destructive"><Loader2 v-if="false" /><Trash2 class="w-3 h-3" /></button>
           </div>
        
           <!-- Input Wrapper -->
           <div class="relative flex items-center bg-accent/50 hover:bg-accent/80 transition-colors rounded-[2rem] border border-transparent focus-within:bg-background focus-within:border-border/50 gemini-input-shadow">
               
               <!-- Upload Button -->
               <Button variant="ghost" size="icon" class="ml-2 rounded-full h-10 w-10 text-muted-foreground hover:text-foreground shrink-0" @click="triggerFileUpload" title="Upload PDF">
                   <Plus class="w-5 h-5 bg-muted-foreground/20 rounded-full p-0.5" />
               </Button>
               <input type="file" ref="fileInput" accept=".pdf" class="hidden" @change="uploadPDF" />

               <Input 
                 v-model="userInput" 
                 placeholder="Enter a prompt here" 
                 class="flex-1 bg-transparent border-none shadow-none focus-visible:ring-0 text-base py-4 h-14 placeholder:text-muted-foreground/70"
                 @keypress="handleKeyPress"
                 :disabled="!currentSessionId" 
               />

               <!-- Send Button -->
               <Button 
                    variant="ghost" 
                    size="icon" 
                    class="mr-2 rounded-full h-10 w-10 shrink-0" 
                    :class="userInput.trim() ? 'text-primary hover:bg-primary/10' : 'text-muted-foreground'"
                    @click="sendMessage"
                    :disabled="!userInput.trim() || loading || !currentSessionId"
               >
                 <Send class="w-5 h-5" />
               </Button>
           </div>
           
           <p class="text-center text-xs text-muted-foreground mt-3 select-none">
              Gemini may display inaccurate info, including about people, so double-check its responses.
           </p>
        </div>
      </div>
    </main>
  </div>
</template>

<style scoped>
:deep(.markdown-content) {
  @apply text-foreground leading-relaxed;
}
:deep(.markdown-content > *:first-child) {
  margin-top: 0;
}
:deep(.markdown-content p) {
  margin-bottom: 1rem;
}
:deep(.markdown-content p:last-child) {
  margin-bottom: 0;
}
:deep(.markdown-content li p) {
  display: inline;
  margin: 0;
}
:deep(.markdown-content h1), 
:deep(.markdown-content h2), 
:deep(.markdown-content h3) {
  font-weight: 500;
  margin-top: 1.5rem;
  margin-bottom: 0.5rem;
  color: hsl(var(--foreground));
}
:deep(.markdown-content pre) {
  @apply bg-muted/50 p-4 rounded-xl my-4 overflow-x-auto text-sm border border-border/50;
}
:deep(.markdown-content code) {
  @apply font-mono text-xs bg-muted/50 px-1 py-0.5 rounded text-foreground;
}
:deep(.markdown-content pre code) {
  @apply bg-transparent p-0 border-none text-foreground;
}
:deep(.markdown-content ul) {
  @apply list-disc list-outside mb-4 space-y-1 ml-4 text-foreground/90;
}
:deep(.markdown-content ol) {
  @apply list-decimal list-outside mb-4 space-y-1 ml-4 text-foreground/90;
}
:deep(.markdown-content li) {
  @apply pl-1;
}
:deep(.markdown-content strong) {
  font-weight: 600;
  color: hsl(var(--foreground));
}
</style>

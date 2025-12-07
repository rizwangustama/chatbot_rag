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
  <div class="flex h-screen w-full bg-background text-foreground overflow-hidden">
    <!-- Sidebar -->
    <aside class="w-64 border-r bg-muted/40 hidden md:flex flex-col">
      <div class="p-4 border-b flex items-center gap-2 font-semibold">
        <Bot class="w-6 h-6 text-primary" />
        <span>RAG Chatbot</span>
      </div>
      
      <div class="flex-1 overflow-y-auto p-4 space-y-2">
        <div class="flex items-center justify-between mb-2">
          <p class="text-xs font-semibold text-muted-foreground uppercase">Sessions</p>
          <Button 
            variant="ghost" 
            size="icon" 
            @click="createNewSession"
            :disabled="!canCreateNewSession"
            title="New Chat (Max 5)"
          >
            <Plus class="h-4 w-4" />
          </Button>
        </div>
        
        <div v-for="session in sessions" :key="session.ID" class="flex items-center gap-1">
          <Button 
            :variant="currentSessionId === session.ID ? 'secondary' : 'ghost'" 
            class="flex-1 justify-start text-sm"
            @click="switchSession(session.ID)"
          >
            <MessageSquare class="mr-2 h-4 w-4" />
            {{ session.Title }}
          </Button>
          <Button 
            variant="ghost" 
            size="icon"
            class="h-8 w-8 text-destructive hover:text-destructive"
            @click="(e) => deleteSession(session.ID, e)"
            title="Delete"
          >
            <Trash2 class="h-3 w-3" />
          </Button>
        </div>
        
        <p v-if="sessions.length === 0" class="text-xs text-muted-foreground text-center py-4">
          No sessions yet
        </p>
      </div>

      <div class="p-4 border-t space-y-4">
        <div class="flex items-center gap-3 px-2">
          <div class="w-8 h-8 rounded-full bg-primary/20 flex items-center justify-center text-xs font-bold text-primary">
            {{ userEmail.charAt(0).toUpperCase() }}
          </div>
          <div class="overflow-hidden">
            <p class="text-xs font-medium truncate">{{ userEmail }}</p>
          </div>
        </div>
        
        <div class="flex items-center justify-between">
           <ThemeToggle />
           <Button variant="ghost" size="icon" @click="logout" title="Logout">
             <LogOut class="w-4 h-4" />
           </Button>
        </div>
      </div>
    </aside>

    <!-- Main Chat Area -->
    <main class="flex-1 flex flex-col h-full relative">
      <!-- Mobile Header / Top Bar -->
      <header class="h-14 border-b flex items-center justify-between px-4 bg-background/95 backdrop-blur z-10">
        <div class="flex items-center gap-2 md:hidden">
          <Bot class="w-6 h-6 text-primary" />
          <span class="font-bold">Chatbot</span>
        </div>
        
        <!-- Document Status / Upload -->
        <div class="flex flex-1 justify-end items-center gap-4">
          <div v-if="uploadStatus" class="text-xs text-muted-foreground hidden sm:block">
            {{ uploadStatus }}
          </div>
          <input type="file" ref="fileInput" accept=".pdf" class="hidden" @change="uploadPDF" />
          <Button variant="outline" size="sm" @click="triggerFileUpload">
            <Upload class="w-4 h-4 mr-2" />
            <span class="hidden sm:inline">Upload PDF</span>
            <span class="sm:hidden">PDF</span>
          </Button>
        </div>
      </header>

      <!-- Chat Messages -->
      <div class="flex-1 overflow-y-auto p-4 sm:p-6 scroll-smooth" ref="chatBoxRef">
        <div class="max-w-3xl mx-auto space-y-6">
          <div 
            v-for="(msg, index) in messages" 
            :key="index" 
            :class="cn(
              'flex gap-3 text-sm',
              msg.isBot ? '' : 'flex-row-reverse'
            )"
          >
            <!-- Avatar -->
            <div 
              :class="cn(
                'w-8 h-8 rounded-full flex items-center justify-center shrink-0 border',
                msg.isBot ? 'bg-primary/10 text-primary border-primary/20' : 'bg-muted text-foreground'
              )"
            >
              <Bot v-if="msg.isBot" class="w-5 h-5" />
              <User v-else class="w-5 h-5" />
            </div>

            <!-- Bubble -->
            <div 
              :class="cn(
                'rounded-lg px-4 py-3 max-w-[85%]',
                msg.isBot ? 'bg-card border shadow-sm' : 'bg-primary text-primary-foreground'
              )"
            >
              <div v-if="msg.isBot" v-html="parseMarkdown(msg.text)" class="markdown-content"></div>
              <div v-else>{{ msg.text }}</div>
            </div>
          </div>
          
          <div v-if="loading" class="flex gap-3">
             <div class="w-8 h-8 rounded-full bg-primary/10 flex items-center justify-center shrink-0 border border-primary/20">
                <Bot class="w-5 h-5 text-primary" />
             </div>
             <div class="bg-card border rounded-lg px-4 py-3 shadow-sm flex items-center">
                <Loader2 class="w-4 h-4 animate-spin text-muted-foreground" />
             </div>
          </div>
        </div>
      </div>

      <!-- Input Area -->
      <div class="p-4 border-t bg-background">
        <div class="max-w-3xl mx-auto relative flex gap-2">
          <Input 
            v-model="userInput" 
            placeholder="Ask a question about your document..." 
            class="pr-12 py-6 text-base"
            @keypress="handleKeyPress"
            :disabled="!currentSessionId"
          />
          <Button 
            size="icon" 
            class="absolute right-2 top-1.5 h-9 w-9" 
            @click="sendMessage"
            :disabled="!userInput.trim() || loading || !currentSessionId"
          >
            <Send class="w-4 h-4" />
          </Button>
        </div>
        <p class="text-center text-xs text-muted-foreground mt-2">
          AI can make mistakes. Check important info.
        </p>
      </div>
    </main>
  </div>
</template>

<style scoped>
/* Scoped styles for Markdown content handled by Tailwind typography plugin ideally, but manual for now */
:deep(.markdown-content p) {
  margin-bottom: 0.75rem;
}
:deep(.markdown-content p:last-child) {
  margin-bottom: 0;
}
:deep(.markdown-content pre) {
  @apply bg-muted p-4 rounded-md my-2 overflow-x-auto text-xs;
}
:deep(.markdown-content code) {
  @apply bg-muted px-1 py-0.5 rounded font-mono text-xs;
}
:deep(.markdown-content pre code) {
  @apply bg-transparent p-0;
}
:deep(.markdown-content ul) {
  @apply list-disc list-inside mb-2;
}
:deep(.markdown-content ol) {
  @apply list-decimal list-inside mb-2;
}
:deep(strong) {
  font-weight: 600;
}
</style>

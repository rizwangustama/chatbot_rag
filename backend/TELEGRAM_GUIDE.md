# Telegram Bot - Quick Start Guide

## ✅ Bot is Running!

Your Telegram bot **@my_rag_chatbot** is now live and ready to use!

## 📱 How to Use

### 1. Find Your Bot
- Open Telegram
- Search: `@my_rag_chatbot`
- Click on your bot
- Click `START`

### 2. Upload PDF
- Click the 📎 (attachment) icon
- Select **Document**
- Choose a PDF file
- Send it
- Wait for confirmation: "✅ PDF uploaded successfully!"

### 3. Ask Questions
- Type any question about the PDF
- Bot will answer using RAG
- Example: "What is the main topic of this document?"

## 🎯 Features

- ✅ **PDF Upload** - Up to 2GB per file
- ✅ **RAG Answers** - Context-aware responses
- ✅ **Auto Session** - One session per user (auto-created)
- ✅ **Message History** - Saved to database
- ✅ **Markdown Support** - Formatted responses
- ✅ **Long Messages** - Auto-split if > 4000 chars

## 🔧 Commands

- `/start` - Welcome message and instructions

## 📊 Backend Status

```
✅ Backend running: http://localhost:8080
✅ Telegram bot: @my_rag_chatbot
✅ Bot status: Active and listening
```

## 🧪 Test It Now!

1. Open Telegram
2. Search `@my_rag_chatbot`
3. Send `/start`
4. Upload a PDF
5. Ask questions!

## 🔒 Security

- Bot token is stored in `.env`
- Each Telegram user gets isolated session
- Messages saved to SQLite database

## 📝 Technical Details

- **Library**: `github.com/go-telegram-bot-api/telegram-bot-api/v5`
- **Polling**: Long polling (no webhook needed)
- **Session**: Auto-created per Telegram user ID
- **Email**: `telegram_{user_id}@bot.local`

## 🚀 Next Steps

- Test with real PDF
- Try different questions
- Check message history in database
- Share bot with friends!

---

**Bot is ready! Go test it now!** 🎉

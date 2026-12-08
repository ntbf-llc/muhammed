# Status Check Prompt for ChatGPT Chats

Copy the prompt below and paste it into **each** ChatGPT conversation (or Project)
you want a report from. Review the resulting report before sharing it.

---

## The prompt (copy everything between the lines)

```
Audit the history and attachments you can actually see. State the scope and
any missing context before the report. Use the structure below. Write "None"
when a section is inapplicable and "Unverified" when evidence is missing.
Summarize in your own words. Omit credentials, personal identifiers, raw
customer records, and transcript excerpts. Use task IDs and approved evidence
links only when the intended reader is authorized to see them.

═══════════════════════════════════════
1. CHAT IDENTITY
═══════════════════════════════════════
- Suggested name for this chat (5 words max):
- Topic/category (e.g., business, accounting, coding, personal, learning):
- Approximate date range of our work here (first to last message):

═══════════════════════════════════════
2. PURPOSE & GOAL
═══════════════════════════════════════
- Why was this chat started? What problem was I trying to solve?
- What is the final outcome/deliverable I wanted?
- Has the goal changed or expanded since the chat began? If yes, how?

═══════════════════════════════════════
3. CURRENT STATUS
═══════════════════════════════════════
- Overall status (pick ONE): Not Started / In Progress / Blocked /
  Completed / Abandoned
- Progress estimate: ____% complete, or Unverified
- What exactly was the LAST thing we were working on when the chat
  stopped?

═══════════════════════════════════════
4. WORK COMPLETED
═══════════════════════════════════════
List finished work with its output, latest verified date, and evidence.
Name any validation still pending. A plan or draft proves only that stage.

═══════════════════════════════════════
5. DECISIONS MADE
═══════════════════════════════════════
List all important decisions, choices, or conclusions we reached, so I
don't have to re-decide them later.

═══════════════════════════════════════
6. PENDING TASKS (most important section)
═══════════════════════════════════════
List approved unfinished work as a numbered list. Put suggestions that were
never approved in a separate Optional Ideas list. For each pending task give:
  a) Task description, ID if known, and category
  b) Current status, owner if assigned, and any handoff required
  c) Recorded priority and due date, or Unverified
  d) Latest evidence with date, blocker if any, and concrete next action

═══════════════════════════════════════
7. BLOCKERS & WAITING ON
═══════════════════════════════════════
- Is anything blocked? By what?
- What information, files, decisions, or actions are needed FROM ME
  before work can continue?
- Is anything waiting on a third party (bank, supplier, customer,
  developer, etc.)?

═══════════════════════════════════════
8. RISKS & DEADLINES
═══════════════════════════════════════
- Any deadlines mentioned in this chat (with dates)?
- Anything time-sensitive or at risk if ignored (penalties, expiry,
  lost opportunity)?

═══════════════════════════════════════
9. OPEN QUESTIONS
═══════════════════════════════════════
Questions that were raised in this chat but never answered.

═══════════════════════════════════════
10. RECOMMENDATION
═══════════════════════════════════════
- Single most important NEXT ACTION (one sentence, be specific):
- Recommendation: Keep active / Link to another active chat / Archive as done.
  Keep chats with pending or unverified work active.
- If I only had 15 minutes for this topic today, what should I do?

═══════════════════════════════════════
11. ONE-LINE SUMMARY
═══════════════════════════════════════
Finish with one line in this exact format:
[Chat name] | [Category] | [Status] | [Top pending task] | [Owner]

Be honest and specific. Use only information actually present in this
conversation — do not invent details.
```

The one-line summary in section 11 is designed to be collected from every
chat into a single list. Share the reviewed summaries with the owner-selected
assistant or workspace for a combined overview.

---

## How to use it

1. Open ChatGPT and go to your section/folder of chats.
2. Open a chat, paste the prompt, send it.
3. Record the reviewed summary and unfinished tasks in `STATUS-TRACKER.md`.
4. Repeat for each chat. Merge duplicate task rows using their task IDs or
   verified evidence. Keep the newest verified check and its date.
5. Share the reviewed tracker in an approved workspace for GPT or Claude
   to summarize by category and identify the next owner or handoff.

**Tip for ChatGPT Projects:** if your chats are grouped in a Project, you can
paste the prompt once in a new chat inside that Project and add: "Consider all
files and chats in this project," though per-chat results are more reliable.

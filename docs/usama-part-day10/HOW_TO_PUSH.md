# উসামার অংশ: পুরোনো 2/2 কোড সরানো + CR/Election শুধু CSE 23, GitHub-এ push করার নিয়ম

এই ফোল্ডারে একটা patch আছে। এটা একটা রেডি কমিট, যাবে **Usama <editingshop005@gmail.com>** নামে।

| Patch | কী আছে |
|---|---|
| `patches/0001-remove-2-2-code-cse23-cr.patch` | পুরোনো 2/2-এর কোর্স আর অ্যাটেন্ডেন্স কোড মুছে ফেলা, CR আর Election শুধু CSE 23 |

> **আগে দেখে নাও:** আফিফের কমিট (*3/1 everywhere, students open on today's classes …*) GitHub-এর `main`-এ আছে কিনা। না থাকলে স্ক্রিপ্ট থেমে বলবে "Ask Afif to push first"। (আফিফ এটা push করে দিয়েছে।)

---

## উপায় ১: স্ক্রিপ্ট দিয়ে (সবচেয়ে সহজ)

**Mac / Linux** (Terminal-এ):
```bash
bash PUSH_TO_GITHUB.sh ~/Desktop/proj250
```
(`~/Desktop/proj250`-এর জায়গায় তোমার proj250 ফোল্ডারের path দাও)

**Windows:** `PUSH_TO_GITHUB.bat`-এ ডাবল-ক্লিক করো, তারপর proj250 ফোল্ডারের path লেখো।

ইমেইল জিজ্ঞেস করলে শুধু **Enter** চাপো। বাকি সব স্ক্রিপ্ট নিজে করবে। শেষে নিচের **"শেষ ধাপ: Pull Request"** করো।

---

## উপায় ২: নিজে git কমান্ড দিয়ে

ধরে নিচ্ছি zip খোলা হয়েছে `~/Downloads/usama_part_day10`-এ।

```bash
cd proj250
git checkout main
git pull origin main                      # আফিফের সর্বশেষ কোড
git config user.name "Usama"
git config user.email "editingshop005@gmail.com"
git checkout -b usama/cleanup-3-1
git am -3 ~/Downloads/usama_part_day10/patches/0001-remove-2-2-code-cse23-cr.patch
cd backend && go test ./... && cd ..      # Go থাকলে; সব লাইনে ok আসবে
git push -u origin usama/cleanup-3-1
```
Windows (Git Bash) হলে path হবে: `/c/Users/<তোমার নাম>/Downloads/usama_part_day10/patches/0001-remove-2-2-code-cse23-cr.patch`

> **patch না বসলে:** `git am --abort` চালাও, তারপর error message-টা আফিফকে পাঠাও।

---

## শেষ ধাপ: Pull Request

1. https://github.com/afifzamankhan-lab/proj250 খোলো।
2. **"Compare & pull request"** চাপো।
3. দেখে নাও: **base: `main`** ← **compare: `usama/cleanup-3-1`**
4. Title: `Remove old 2/2 code, CR and elections for CSE 23 only (Usama)`
5. Description-এ `PR_DESCRIPTION.md`-এর লেখা কপি-পেস্ট করো।
6. **Create pull request** চাপো। আফিফ merge করবে।

---

## ভাইভার জন্য: তোমার কোড কী করে (সহজ ভাষায়)

1. **কেন মুছলাম:** আমরা এখন 3/1-এ। পুরোনো 2/2-এর ডেমো কোর্স (`internal/course`) আর ডেমো অ্যাটেন্ডেন্স (`internal/attendance`-এর handler/service/models) রয়ে গিয়েছিল, তাই কোনো কোনো জায়গায় 2/2 দেখাত। এখন এগুলো নেই, আর `router.go` থেকে `/courses` আর `/attendance` route-ও সরানো হয়েছে। অপ্রয়োজনীয় route না থাকলে আক্রমণের সুযোগও কমে।
2. **কী রেখে দিলাম:** `attendance/rules.go`-তে তিনটা ছোট ফাংশন:
   - `ClassifyStatus`: ৭৫% বা বেশি হলে পরীক্ষা দিতে পারবে, কম হলে পারবে না।
   - `ComputeSafeBunks`: আর কয়টা ক্লাস মিস করলেও ৭৫%-এর উপরে থাকবে।
   - `ComputeNeededClasses`: ৭৫%-এ উঠতে টানা কয়টা ক্লাস করতে হবে।

   টিচার যে আসল অ্যাটেন্ডেন্স নেয় (`internal/classroom`), সেটা এই ফাংশনগুলো দিয়েই স্টুডেন্টকে হিসাব দেখায়।
3. **CR/Election শুধু CSE 23:** পোর্টালটা শুধু আমাদের ব্যাচের জন্য। তাই Developer Panel-এ CR Management আর CR Election-এ শুধু CSE 23 দেখায়। অন্য ব্যাচের জন্য election খুলতে চাইলে Go সার্ভার নিজেই আটকায় (`ErrBadBatch`)। আর batch-এর তালিকা আসে একটা জায়গা থেকে: `auth.RunningBatches`।
4. **টেস্ট:** `go test ./internal/attendance/` ৭৫%-এর নিয়ম আর bunk-এর হিসাব চেক করে।

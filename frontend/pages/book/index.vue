<script setup lang="ts">
interface Book {
  id: number
  title: string
  author: string
  published_year: number
}

interface BooksResponse {
  data: Book[]
  page: number
  limit: number
  total: number
  total_pages: number
}

const keyword = ref('')
const page = ref(1)
const limit = ref(20)

watch(keyword, () => {
  page.value = 1
})

const { data, pending, error } = await useFetch<BooksResponse>('/api/books', {
  query: { q: keyword, page, limit },
  watch: [keyword, page, limit],
})

function prevPage() {
  if (page.value > 1) page.value -= 1
}

function nextPage() {
  if (data.value && page.value < data.value.total_pages) page.value += 1
}
</script>

<template>
  <main class="container">
    <h1>書籍検索</h1>

    <input
      v-model="keyword"
      type="text"
      placeholder="タイトル・著者名で検索"
      class="search-input"
    />

    <p v-if="pending">読み込み中...</p>
    <p v-else-if="error">取得に失敗しました</p>

    <table v-else>
      <thead>
        <tr>
          <th>ID</th>
          <th>タイトル</th>
          <th>著者</th>
          <th>出版年</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="book in data?.data ?? []" :key="book.id">
          <td>{{ book.id }}</td>
          <td>{{ book.title }}</td>
          <td>{{ book.author }}</td>
          <td>{{ book.published_year }}</td>
        </tr>
      </tbody>
    </table>

    <p v-if="!pending && !error && (data?.data?.length ?? 0) === 0">該当する書籍がありません</p>

    <div v-if="data" class="pagination">
      <button :disabled="page <= 1" @click="prevPage">前へ</button>
      <span>{{ data.page }} / {{ data.total_pages }}</span>
      <button :disabled="page >= data.total_pages" @click="nextPage">次へ</button>
    </div>
  </main>
</template>

<style scoped>
.container {
  max-width: 720px;
  margin: 0 auto;
  padding: 2rem 1rem;
  font-family: sans-serif;
}
.search-input {
  width: 100%;
  padding: 0.5rem;
  margin-bottom: 1rem;
  font-size: 1rem;
  box-sizing: border-box;
}
table {
  width: 100%;
  border-collapse: collapse;
}
th,
td {
  border-bottom: 1px solid #ddd;
  padding: 0.5rem;
  text-align: left;
}
.pagination {
  margin-top: 1rem;
  display: flex;
  gap: 1rem;
  align-items: center;
}
</style>

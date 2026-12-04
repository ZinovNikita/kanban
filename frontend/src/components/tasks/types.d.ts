interface Task {
  id: string
  title: string
  description: string
  group_id: string
  group: Group
  executor_id?: string
  executor?: User
  deadline?: string
}
interface Comment {
  id: string
  content: string
  created_at: string
  author_name?: string
}

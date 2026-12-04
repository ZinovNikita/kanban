interface Task {
  id: string
  title: string
  description: string
  group_id: string
  executor_id?: string | null
  deadline?: string | null
}

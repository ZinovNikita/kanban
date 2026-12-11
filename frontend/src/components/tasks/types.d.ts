interface Task {
  id: string
  title: string
  description: string
  group_id: string
  group: Group
  position: number
  created_by_id: string
  executor_id?: string
  executor?: User
  deadline?: string
}
interface Comment {
  id: string
  task_id: string
  comment: string
  created_at: string
  created_by: User
}

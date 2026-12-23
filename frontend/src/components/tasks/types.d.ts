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
  tags: string[]
  checklist: CheckListItem[]
}
interface Comment {
  id: string
  task_id: string
  task: Task
  comment: string
  created_at: string
  created_by: User
}
interface Audit {
  id: string
  entity_id: string
  model_name: string
  action: string
  created_at: string
  created_by: User
}
interface Attachment {
  id: string
  entity_id: string
  model_name: string
	file_name: string
	storage_key: string
	mime_type: string
	size: number  
}

interface Group {
  id: string
  view_id: string
  name: string
  position: number,
  view: View
}
interface MovePayload {
	task_id: string
	from_group_id: string
	to_group_id: string,
	from_view_id: string
	to_view_id: string,
  message: string
}

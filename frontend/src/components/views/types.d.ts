interface View {
  id: string
  name: string
  created_by_id: string | null
  created_at: string
}

interface Access {
  id: string
  created_by_id: string | null
  created_at: string
  user_id: string
  user: User
  view_id: string
  view: View
}

interface Template {
  id: string
  created_by_id: string | null
  created_at: string
  name: string
  groups: string[]
}
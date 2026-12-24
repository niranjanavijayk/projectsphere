export type Role = 'super_admin' | 'org_admin' | 'project_manager' | 'team_member';

// Shape of a user
export interface User {
  id: number;
  name: string;
  email: string;
  role: Role;
  tenant_id?: number;
  is_active: boolean;
}

export const ROLE_LABELS: Record<Role, string> = {
  super_admin: 'Super Admin',
  org_admin: 'Organization Admin',
  project_manager: 'Project Manager',
  team_member: 'Team Member',
};

export const homeFor = (role: Role) => (role === 'super_admin' ? '/platform' : '/dashboard');

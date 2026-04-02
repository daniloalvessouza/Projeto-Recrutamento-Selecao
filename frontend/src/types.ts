export type User = {
  id: number;
  email: string;
  role: 'recruiter' | 'candidate';
  emailVerified?: boolean;
  fullName?: string;
  createdAt: string;
};

export type UserProfile = {
  id: number;
  email: string;
  role: 'recruiter' | 'candidate';
  fullName: string;
  phone: string;
  location: string;
  headline: string;
  summary: string;
  skills: string;
  experienceYears: number;
  education: string;
  portfolioUrl: string;
  linkedinUrl: string;
  createdAt: string;
  updatedAt: string;
};

export type Vacancy = {
  id: number;
  title: string;
  description: string;
  location: string;
  workModel: string;
  status?: 'aberta' | 'concluida' | string;
  createdAt: string;
  createdBy: {
    id: number;
    email: string;
  };
  applicationsCount?: number;
};

export type Application = {
  id: number;
  status: string;
  createdAt: string;
  updatedAt: string;
  candidate: {
    id: number;
    email: string;
    avatarUrl?: string;
    fullName?: string;
    phone?: string;
    location?: string;
    headline?: string;
    summary?: string;
    skills?: string;
    experienceYears?: number;
    education?: string;
    portfolioUrl?: string;
    linkedinUrl?: string;
  };
  vacancy: Vacancy;
};

export type AuthResponse = {
  user: User;
};

export type RegisterResponse = {
  message: string;
  email: string;
  debugCode?: string;
};

export type PaginationMeta = {
  page: number;
  pageSize: number;
  total: number;
  totalPages: number;
};

export type RecruiterDashboardMetrics = {
  kpis: {
    totalVacancies: number;
    totalApplications: number;
  };
  funnel: Array<{
    status: string;
    label: string;
    count: number;
  }>;
  byVacancy: Array<{
    vacancyId: number;
    title: string;
    count: number;
  }>;
  timelineDays: Array<{
    day: string;
    count: number;
  }>;
};
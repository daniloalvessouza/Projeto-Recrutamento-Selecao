import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { ProfilePage } from './ProfilePage';

const { mockApiGet, mockApiPut } = vi.hoisted(() => ({
  mockApiGet: vi.fn(),
  mockApiPut: vi.fn(),
}));

vi.mock('../lib/api', () => ({
  api: {
    get: mockApiGet,
    put: mockApiPut,
  },
}));

describe('ProfilePage', () => {
  beforeEach(() => {
    mockApiGet.mockReset();
    mockApiPut.mockReset();
  });

  it('loads profile and saves updated data', async () => {
    const user = userEvent.setup();

    mockApiGet.mockResolvedValue({
      data: {
        profile: {
          id: 1,
          email: 'candidate@mail.com',
          role: 'candidate',
          fullName: 'Candidate Name',
          phone: '1199999',
          location: 'São Paulo',
          headline: 'Frontend Engineer',
          summary: 'Resumo inicial',
          skills: 'React, TypeScript',
          experienceYears: 3,
          education: 'SI',
          portfolioUrl: 'https://github.com/user',
          linkedinUrl: 'https://linkedin.com/in/candidate-name',
          createdAt: '2026-01-01',
          updatedAt: '2026-01-02',
        },
      },
    });
    mockApiPut.mockResolvedValue({ data: {} });

    render(<ProfilePage />);

    expect(screen.getByText('Carregando seus dados...')).toBeInTheDocument();

    await screen.findByRole('heading', { name: 'Gerenciar meus dados' });

    const headlineInput = screen.getByRole('textbox', { name: 'Titulo profissional' });
    await user.clear(headlineInput);
    await user.type(headlineInput, 'Senior Frontend Engineer');

    await user.click(screen.getByRole('button', { name: 'Salvar meus dados' }));

    await waitFor(() => {
      expect(mockApiPut).toHaveBeenCalledWith('/users/me/profile', expect.objectContaining({
        headline: 'Senior Frontend Engineer',
      }));
    });

    expect(screen.getByText('Dados do curriculo salvos com sucesso.')).toBeInTheDocument();
  });

  it('imports linkedin data into form', async () => {
    const user = userEvent.setup();
    mockApiGet.mockResolvedValue({
      data: {
        profile: {
          id: 1,
          email: 'candidate@mail.com',
          role: 'candidate',
          fullName: '',
          phone: '',
          location: '',
          headline: '',
          summary: '',
          skills: '',
          experienceYears: 0,
          education: '',
          portfolioUrl: '',
          linkedinUrl: 'https://linkedin.com/in/john-doe',
          createdAt: '2026-01-01',
          updatedAt: '2026-01-02',
        },
      },
    });

    render(<ProfilePage />);

    await screen.findByRole('heading', { name: 'Gerenciar meus dados' });
    await user.click(screen.getByRole('button', { name: 'Importar do LinkedIn' }));

    expect(screen.getByText('Dados pre-preenchidos com base no LinkedIn. Revise e salve.')).toBeInTheDocument();
    expect(screen.getByDisplayValue('John Doe')).toBeInTheDocument();
  });
});

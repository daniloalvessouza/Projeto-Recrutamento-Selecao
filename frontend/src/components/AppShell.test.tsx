import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { AppShell } from './AppShell';

const { mockSidebar, mockHeader } = vi.hoisted(() => ({
  mockSidebar: vi.fn(),
  mockHeader: vi.fn(),
}));

vi.mock('./Sidebar', () => ({
  Sidebar: (props: { showCloseButton: boolean; onClose: () => void }) => {
    mockSidebar(props);
    return <div data-testid="sidebar">Sidebar</div>;
  },
}));

vi.mock('./Header', () => ({
  Header: (props: { showMenuButton: boolean; onMenuToggle: () => void }) => {
    mockHeader(props);
    return (
      <button type="button" data-testid="menu-toggle" onClick={props.onMenuToggle}>
        Toggle
      </button>
    );
  },
}));

vi.mock('./Footer', () => ({
  Footer: () => <div data-testid="footer">Footer</div>,
}));

function setViewport(width: number) {
  Object.defineProperty(window, 'innerWidth', {
    value: width,
    writable: true,
    configurable: true,
  });
}

describe('AppShell', () => {
  beforeEach(() => {
    mockSidebar.mockReset();
    mockHeader.mockReset();
  });

  it('renders desktop layout by default on large screens', () => {
    setViewport(1200);

    render(
      <AppShell>
        <div>Conteúdo</div>
      </AppShell>,
    );

    const wrapper = document.querySelector('.app-shell');
    expect(wrapper).toHaveClass('is-desktop');
    expect(screen.queryByRole('button', { name: 'Toggle' })).toBeInTheDocument();
    expect(mockHeader).toHaveBeenCalledWith(expect.objectContaining({ showMenuButton: false }));
    expect(mockSidebar).toHaveBeenCalledWith(expect.objectContaining({ showCloseButton: false }));
  });

  it('opens and closes mobile sidebar with overlay interactions', async () => {
    const user = userEvent.setup();
    setViewport(700);

    render(
      <AppShell>
        <div>Conteúdo móvel</div>
      </AppShell>,
    );

    const wrapper = document.querySelector('.app-shell');
    expect(wrapper).toHaveClass('is-mobile');
    expect(mockHeader).toHaveBeenCalledWith(expect.objectContaining({ showMenuButton: true }));
    expect(mockSidebar).toHaveBeenCalledWith(expect.objectContaining({ showCloseButton: true }));

    await user.click(screen.getByTestId('menu-toggle'));
    expect(wrapper).toHaveClass('sidebar-open');

    const overlay = document.querySelector('.sidebar-overlay');
    expect(overlay).toBeInTheDocument();

    if (overlay instanceof HTMLElement) {
      await user.click(overlay);
    }

    expect(wrapper).not.toHaveClass('sidebar-open');
  });
});

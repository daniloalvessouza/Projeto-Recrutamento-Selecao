import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { Footer } from './Footer';

describe('Footer', () => {
  it('renders year and stack text', () => {
    render(<Footer />);

    expect(screen.getByText(new RegExp(`${new Date().getFullYear()}`))).toBeInTheDocument();
    expect(screen.getByText('Construído com Go + React')).toBeInTheDocument();
  });
});

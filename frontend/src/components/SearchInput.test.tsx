import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, it, expect, vi } from 'vitest';
import { SearchInput } from './SearchInput';

describe('SearchInput', () => {
  it('renders the search input and button', () => {
    render(<SearchInput onSearch={vi.fn()} loading={false} />);
    expect(screen.getByRole('textbox')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /search/i })).toBeInTheDocument();
  });

  it('calls onSearch when form is submitted', async () => {
    const user = userEvent.setup();
    const onSearch = vi.fn();
    render(<SearchInput onSearch={onSearch} loading={false} />);

    const input = screen.getByRole('textbox');
    await user.type(input, 'beach holiday spain');
    await user.click(screen.getByRole('button', { name: /search/i }));

    expect(onSearch).toHaveBeenCalledWith('beach holiday spain');
  });

  it('calls onSearch on Enter key', async () => {
    const user = userEvent.setup();
    const onSearch = vi.fn();
    render(<SearchInput onSearch={onSearch} loading={false} />);

    const input = screen.getByRole('textbox');
    await user.type(input, 'beach{Enter}');

    expect(onSearch).toHaveBeenCalledWith('beach');
  });

  it('does not submit empty query', async () => {
    const user = userEvent.setup();
    const onSearch = vi.fn();
    render(<SearchInput onSearch={onSearch} loading={false} />);

    await user.click(screen.getByRole('button', { name: /search/i }));
    expect(onSearch).not.toHaveBeenCalled();
  });

  it('disables input and button when loading', () => {
    render(<SearchInput onSearch={vi.fn()} loading={true} />);
    expect(screen.getByRole('textbox')).toBeDisabled();
  });
});

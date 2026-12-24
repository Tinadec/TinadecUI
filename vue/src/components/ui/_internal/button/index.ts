import type { VariantProps } from 'class-variance-authority'
import { cva } from 'class-variance-authority'

export { default as Button } from './Button.vue'

export const buttonVariants = cva(
  'inline-flex shrink-0 items-center justify-center gap-1.5 whitespace-nowrap rounded-[var(--radius-control,6px)] text-[13px] font-medium transition-[background-color,border-color,color,transform,box-shadow] duration-150 ease-out active:scale-[0.985] motion-reduce:transition-none motion-reduce:active:scale-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--focus-ring-color,var(--accent-primary))] focus-visible:ring-offset-1 focus-visible:ring-offset-transparent disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*=\'size-\'])]:size-4 aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive',
  {
    variants: {
      variant: {
        default: 'bg-[var(--bg-primary-button,var(--primary))] text-[var(--text-on-primary,var(--primary-foreground))] shadow-[inset_0_1px_0_rgba(255,255,255,0.16),0_1px_2px_rgba(0,0,0,0.12)] hover:bg-[var(--bg-primary-button-hover,var(--primary))]',
        destructive: 'bg-destructive text-destructive-foreground shadow-[inset_0_1px_0_rgba(255,255,255,0.14),0_1px_2px_rgba(0,0,0,0.12)] hover:bg-destructive/90',
        outline: 'border border-[var(--border-default)] bg-[var(--surface-button)] text-[var(--text-primary)] shadow-[0_1px_1px_rgba(0,0,0,0.04)] hover:bg-[var(--surface-button-hover)] hover:border-[var(--border-input-focus)]',
        secondary: 'border border-[var(--border-muted)] bg-[var(--surface-button)] text-[var(--text-primary)] hover:bg-[var(--surface-button-hover)] hover:border-[var(--border-default)]',
        ghost: 'text-[var(--text-secondary)] hover:bg-[var(--surface-hover)] hover:text-[var(--text-primary)]',
        link: 'text-[var(--text-link,var(--accent-primary))] underline-offset-4 hover:underline',
      },
      size: {
        'default': 'h-[var(--control-height-md,34px)] px-3.5 py-1.5 has-[>svg]:px-3',
        'xs': 'h-[var(--control-height-xs,26px)] rounded-[var(--radius-control,6px)] px-2 text-[11px] has-[>svg]:px-1.5',
        'sm': 'h-[var(--control-height-sm,30px)] rounded-[var(--radius-control,6px)] gap-1.5 px-3 text-xs has-[>svg]:px-2.5',
        'lg': 'h-[var(--control-height-lg,40px)] rounded-[var(--radius-control-md,8px)] px-6 text-[13px] has-[>svg]:px-4',
        'icon': 'size-[var(--control-height-md,34px)] rounded-[var(--radius-control,6px)]',
        'icon-xs': 'size-[var(--control-height-xs,26px)] rounded-[var(--radius-control,6px)]',
        'icon-sm': 'size-[var(--control-height-sm,30px)] rounded-[var(--radius-control,6px)]',
        'icon-lg': 'size-[var(--control-height-lg,40px)] rounded-[var(--radius-control-md,8px)]',
      },
    },
    defaultVariants: {
      variant: 'default',
      size: 'default',
    },
  },
)

export type ButtonVariants = VariantProps<typeof buttonVariants>

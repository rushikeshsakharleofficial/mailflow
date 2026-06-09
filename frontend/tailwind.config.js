/** @type {import('tailwindcss').Config} */
export default {
	content: ['./src/**/*.{html,js,svelte,ts}'],
	theme: {
		extend: {
			colors: {
				primary: '#007AFF',
				'primary-tint': '#EBF5FF',
				'text-primary': '#1D1D1F',
				'text-secondary': '#6E6E73',
				'text-tertiary': '#AEAEB2',
				separator: '#E5E5EA',
				surface: '#F5F5F7',
				danger: '#FF3B30',
				success: '#34C759',
				warning: '#FF9500',
				'provider-google': '#EA4335',
				'provider-outlook': '#0078D4',
				'provider-zoho': '#F58220',
				'provider-smtp': '#6E6E73'
			},
			fontFamily: {
				sans: ['Inter', 'system-ui', '-apple-system', 'sans-serif']
			},
			borderRadius: {
				xs: '4px',
				sm: '6px',
				DEFAULT: '8px',
				md: '10px',
				lg: '12px',
				xl: '16px'
			},
			fontSize: {
				'2xs': ['11px', '14px'],
				xs: ['12px', '16px'],
				sm: ['13px', '18px'],
				base: ['15px', '20px'],
				body: ['17px', '24px'],
				title: ['22px', '28px'],
				xl: ['28px', '34px'],
				'2xl': ['34px', '41px']
			},
			boxShadow: {
				card: '0 1px 3px rgba(0,0,0,0.08)',
				modal: '0 8px 40px rgba(0,0,0,0.12)',
				'modal-lg': '0 16px 64px rgba(0,0,0,0.16)'
			}
		}
	},
	plugins: [require('@tailwindcss/typography')]
};

/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        mongo: {
          green: '#00ED64',
          'green-dark': '#00684A',
          'green-light': '#E3FCF7',
        },
      },
    },
  },
  plugins: [],
}

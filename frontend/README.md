# Event-to-Insight Frontend

A modern React.js frontend for the Event-to-Insight system, providing an intuitive interface for AI-powered IT knowledge base searches.

## Features

- **Modern UI/UX**: Beautiful gradient design with smooth animations
- **Responsive Design**: Works seamlessly on desktop and mobile devices
- **Real-time Search**: Instant search results with loading states
- **Article Modal**: Click on articles to view full content
- **Error Handling**: User-friendly error messages and validation
- **Accessibility**: Proper focus states and keyboard navigation

## Technologies Used

- **React 18**: Latest React with hooks and modern patterns
- **CSS3**: Custom styling with animations and responsive design
- **Lucide React**: Beautiful, customizable icons
- **Fetch API**: Modern HTTP client for API communication

## Setup

1. **Install Node.js** (version 16 or higher)

2. **Install dependencies**:
   ```bash
   npm install
   ```

3. **Start development server**:
   ```bash
   npm start
   ```

4. **Build for production**:
   ```bash
   npm run build
   ```

5. **Run tests**:
   ```bash
   npm test
   ```

## Project Structure

```
src/
├── App.js          # Main application component
├── App.css         # Component-specific styles
├── index.js        # Application entry point
└── index.css       # Global styles and variables
```

## Features in Detail

### Search Interface
- Clean, modern search bar with placeholder text
- Real-time input validation
- Loading states with animated spinner
- Error handling with user-friendly messages

### Results Display
- AI-generated summary with confidence scoring
- List of relevant articles with clickable previews
- Processing time and query ID information
- Responsive grid layout for articles

### Article Modal
- Full-screen modal for article content
- Article tags display
- Smooth animations and transitions
- Click outside to close functionality

### Responsive Design
- Mobile-first approach
- Adaptive layouts for different screen sizes
- Touch-friendly interface elements
- Optimized for both desktop and mobile

## API Integration

The frontend communicates with the Go backend via:
- **POST /api/search-query**: Submit search queries
- **Proxy Configuration**: Automatically routes to localhost:8080 in development

## Styling

- **CSS Variables**: Consistent color scheme and spacing
- **Flexbox/Grid**: Modern layout techniques
- **Animations**: Smooth transitions and hover effects
- **Gradients**: Beautiful background and button designs

## Browser Support

- Chrome (latest)
- Firefox (latest)
- Safari (latest)
- Edge (latest)

## Development

### Adding New Features
1. Create new components in the `src/` directory
2. Add corresponding styles to `App.css`
3. Update the main `App.js` component
4. Test on multiple devices and browsers

### Styling Guidelines
- Use CSS classes for component styling
- Maintain consistent spacing and typography
- Ensure accessibility with proper contrast ratios
- Test responsive behavior on multiple screen sizes

## Future Enhancements

- **Search History**: Save and display previous searches
- **Favorites**: Bookmark frequently accessed articles
- **Advanced Filters**: Category and tag-based filtering
- **Dark Mode**: Toggle between light and dark themes
- **Offline Support**: Service worker for offline functionality
- **Analytics**: Track user behavior and search patterns

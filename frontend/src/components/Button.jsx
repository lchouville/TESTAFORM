import Icon from './Icon'
import './Button.css'

// Bouton unique de l'app. variant : primary (rouge), secondary (contour),
// block (pleine largeur, ex. « Se connecter »).
export default function Button({ variant = 'primary', icon, children, className = '', type = 'button', ...props }) {
  return (
    <button type={type} className={`btn btn--${variant} ${className}`} {...props}>
      {icon && <Icon name={icon} />}
      {children}
    </button>
  )
}

import { useState } from 'react'
import Button from './Button'
import Icon from './Icon'
import './TextField.css'

// Champ de formulaire : libellé + icône de tête + input (+ action en fin).
export default function TextField({ id, label, icon, trailing, ...inputProps }) {
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <div className="field__control">
        {icon && <Icon name={icon} className="field__icon" />}
        <input id={id} name={id} className={trailing ? 'has-trailing' : undefined} {...inputProps} />
        {trailing && <span className="field__trailing">{trailing}</span>}
      </div>
    </div>
  )
}

// Variante mot de passe : réutilise TextField avec le bouton afficher/masquer.
export function PasswordField(props) {
  const [visible, setVisible] = useState(false)
  return (
    <TextField
      icon="lock"
      {...props}
      type={visible ? 'text' : 'password'}
      trailing={
        <Button
          variant="ghost"
          icon={visible ? 'eyeOff' : 'eye'}
          aria-pressed={visible}
          aria-label={visible ? 'Masquer le mot de passe' : 'Afficher le mot de passe'}
          onClick={() => setVisible((v) => !v)}
        />
      }
    />
  )
}

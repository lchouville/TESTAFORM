import './Backdrop.css'

// Fond « piste d'athlétisme » commun au login et au contenu des pages.
// L'image est déclarée en CSS (avec media query) pour que le
// navigateur ne télécharge que la variante utile : 18 Ko sur mobile,
// 35 Ko sur grand écran (contre 1,3 Mo pour le PNG d'origine).
export default function Backdrop({ fixed = false }) {
  return <div className={fixed ? 'backdrop backdrop--fixed' : 'backdrop'} aria-hidden="true" />
}

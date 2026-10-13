import './Alert.css'

export default function Alert({ children }) {
  return (
    <div className="alert" role="alert">
      {children}
    </div>
  )
}

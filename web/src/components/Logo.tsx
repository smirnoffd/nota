type LogoProps = {
  size?: number
}

export default function Logo({ size = 32 }: LogoProps) {
  return (
    <svg width={size} height={size} viewBox="0 0 64 64" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
      <rect width="64" height="64" rx="16" fill="#242424" />
      <path d="M18 45V19H25L39 35V19H46V45H39L25 29V45H18Z" fill="white" />
    </svg>
  )
}

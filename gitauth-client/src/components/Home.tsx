export default function Home() {
  return (
    <button onClick={() => window.location.href = "http://localhost:3000/auth/github/"}>
        Login with GitHub
    </button>
  );
}

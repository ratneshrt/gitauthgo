import { useEffect, useState } from "react";

interface User {
    login: any
    avatar_url: string
    name: string
    bio: string
    followers: any
}

export default function Dashboard() {
  const [user, setUser] = useState<User | null>(null);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const userJSON = params.get("user");

    if (userJSON) {
      setUser(JSON.parse(userJSON));
    }
  }, []);

  if (!user) return <h2>Loading...</h2>;

  return (
    <div>
      <h1>Welcome, {user.login}</h1>
      <img src={user.avatar_url} width="100" alt="avatar" />
      <p>Name: {user.login}</p>
      <p>Bio: {user.bio}</p>
      <p>Followers: {user.followers}</p>
    </div>
  );
}

import { Card } from "../components/ui";
import ProfileForm from "../components/ProfileForm";
import { useMaster } from "./CabinetLayout";

export default function ProfilePage() {
  const master = useMaster();
  return (
    <Card>
      <ProfileForm key={master.id} master={master} />
    </Card>
  );
}

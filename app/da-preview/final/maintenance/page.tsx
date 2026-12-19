import type { Metadata } from 'next';
import { FinalMaintenancePage } from '@/components/lassez-final/FinalMaintenancePage';

export const metadata: Metadata = {
  title: 'Disponibilité et maintenance · L’Assez',
  description:
    'État des services et modes de continuité éditoriale de L’Assez.',
};

export default function MaintenanceRoute() {
  return <FinalMaintenancePage />;
}

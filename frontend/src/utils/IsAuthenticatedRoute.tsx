import { Navigate, Outlet } from 'react-router-dom';
import { useAuth } from './AuthContext';
import { useOnboarding } from './OnboardingContext';

const IsAuthenticatedRoute = () => {
  const { isAuth } = useAuth();
  const { isOnboarded } = useOnboarding();

  if (isAuth === null || isOnboarded === null) {
    return <div>Loading...</div>;
  }

  console.log('Auth Status:', isAuth);
  console.log('Onboarding Status:', isOnboarded);

  if (!isAuth) {
    return <Navigate to="/login" />;
  }

  if (!isOnboarded) {
    return <Navigate to="/welcome" />;
  }

  return <Outlet />;
};

export default IsAuthenticatedRoute;

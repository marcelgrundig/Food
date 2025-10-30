import { Navigate, Outlet } from 'react-router-dom';
import { useAuth } from './AuthContext';

const PrivateRoute = () => {
  const { isAuth } = useAuth();

  if (isAuth === null) {
    return <div>Loading...</div>;
  }

  console.log(isAuth);

  return isAuth ? <Outlet /> : <Navigate to="/login" />;
};

export default PrivateRoute;

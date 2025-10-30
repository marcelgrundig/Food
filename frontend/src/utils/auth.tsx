import api from './api';

export async function getAuthenticationStatus(): Promise<{ isAuthenticated: boolean; user?: any }> {
  try {
    const response = await api.get('/auth/authenticated/user', {
    });
    if (response.status == 200) {

      const result = await response.data; // Assuming the user data is returned as JSON
      console.log(result)
      return { isAuthenticated: true, user: result };  
    }
    return { isAuthenticated: false };
  } catch (error) {
    console.error('Error checking authentication:', error);
    return { isAuthenticated: false };  
  }
}
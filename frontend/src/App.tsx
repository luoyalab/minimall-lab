import { Navigate, Route, Routes } from "react-router-dom";
import Layout from "./components/Layout";
import HomePage from "./storefront/HomePage";
import OrdersPage from "./storefront/OrdersPage";
import LoginPage from "./storefront/LoginPage";
import CartPage from "./storefront/CartPage";
import MePage from "./storefront/MePage";
import AdminDashboardPage from "./admin/AdminDashboardPage";
import ProductDetailPage from "./storefront/ProductDetailPage";
import AdminLayout from "./admin/AdminLayout";
import AdminProductsPage from "./admin/AdminProductsPage";
import AdminPublishPage from "./admin/AdminPublishPage";
import AdminOrdersPage from "./admin/AdminOrdersPage";
import AdminFlashSalesPage from "./admin/AdminFlashSalesPage";
import AdminLoginPage from "./admin/AdminLoginPage";

export default function App() {
  return (
    <Routes>
      <Route path="/admin-login" element={<AdminLoginPage />} />
      <Route path="/admin" element={<AdminLayout />}>
        <Route index element={<AdminDashboardPage />} />
        <Route path="publish" element={<AdminPublishPage />} />
        <Route path="products" element={<AdminProductsPage />} />
        <Route path="orders" element={<AdminOrdersPage />} />
        <Route path="flash-sales" element={<AdminFlashSalesPage />} />
      </Route>

      <Route element={<Layout />}>
        <Route path="/" element={<HomePage />} />
        <Route path="/products/:productID" element={<ProductDetailPage />} />
        <Route path="/cart" element={<CartPage />} />
        <Route path="/orders" element={<OrdersPage />} />
        <Route path="/me" element={<MePage />} />
        <Route path="/login" element={<LoginPage />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  );
}

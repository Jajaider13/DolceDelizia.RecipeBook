import { HashRouter, Routes, Route } from "react-router-dom";
import { MainLayout } from "./components/templates/MainLayout";
import { DashboardPage } from "./features/dashboard/DashboardPage";
import { IngredientsPage } from "./features/ingredients/IngredientsPage";
import { RecipesListPage } from "./features/recipes/RecipesListPage";
import { RecipeFormPage } from "./features/recipes/RecipeFormPage";
import { RecipeDetailScalePage } from "./features/recipes/RecipeDetailScalePage";
import { RecipeStepByStepPage } from "./features/recipes/RecipeStepByStepPage";
import { ExecutionsPage } from "./features/executions/ExecutionsPage";
import { PantryPage } from "./features/pantry/PantryPage";
import { NotesPage } from "./features/notes/NotesPage";
import { UpcomingPage } from "./features/upcoming/UpcomingPage";
import { PhotosPage } from "./features/photos/PhotosPage";
import { TrendsPage } from "./features/trends/TrendsPage";
import { CostsPage } from "./features/costing/CostsPage";
import { OrdersPage } from "./features/orders/OrdersPage";
import { ShoppingPage } from "./features/shopping/ShoppingPage";
import { FinancePage } from "./features/finance/FinancePage";
import { ClientsPage } from "./features/clients/ClientsPage";
import { SettingsPage } from "./features/settings/SettingsPage";
import { DesignShowcasePage } from "./features/design/DesignShowcasePage";

export default function App() {
  return (
    <HashRouter>
      <Routes>
        <Route element={<MainLayout />}>
          <Route path="/" element={<DashboardPage />} />
          <Route path="/ingredients" element={<IngredientsPage />} />
          <Route path="/recipes" element={<RecipesListPage />} />
          <Route path="/recipes/new" element={<RecipeFormPage />} />
          <Route path="/recipes/:id/edit" element={<RecipeFormPage />} />
          <Route path="/recipes/:id/steps" element={<RecipeStepByStepPage />} />
          <Route path="/recipes/:id" element={<RecipeDetailScalePage />} />
          <Route path="/executions" element={<ExecutionsPage />} />
          <Route path="/pantry" element={<PantryPage />} />
          <Route path="/notes" element={<NotesPage />} />
          <Route path="/upcoming" element={<UpcomingPage />} />
          <Route path="/photos" element={<PhotosPage />} />
          <Route path="/trends" element={<TrendsPage />} />
          <Route path="/costs" element={<CostsPage />} />
          <Route path="/orders" element={<OrdersPage />} />
          <Route path="/clients" element={<ClientsPage />} />
          <Route path="/shopping" element={<ShoppingPage />} />
          <Route path="/finance" element={<FinancePage />} />
          <Route path="/settings" element={<SettingsPage />} />
          <Route path="/design" element={<DesignShowcasePage />} />
        </Route>
      </Routes>
    </HashRouter>
  );
}

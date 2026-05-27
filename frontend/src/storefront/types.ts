export type Product = {
  productID: string;
  name: string;
  price: number;
  spec?: string;
  imageURL?: string;
};

export type ListProductsResponse = {
  items?: Product[];
  total?: number;
};

export type OrderItem = {
  productID: string;
  quantity: number;
  unitPrice: number;
};

export type Order = {
  orderID: string;
  userID: string;
  status: string;
  totalAmount: number;
  createdAt?: string;
  reservationID?: string;
  items: OrderItem[];
};

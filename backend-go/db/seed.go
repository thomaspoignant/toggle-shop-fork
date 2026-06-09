package db

var seedProducts = []*Product{
	{ID: 1, Name: "Light Switch", Price: 19.99, Image: "/img/products/light_switch.jpg", Description: "State of the art light switch for your smart home."},
	{ID: 2, Name: "Network Switch", Price: 199.99, Image: "/img/products/network_switch.jpg", Description: "High-speed network switch for your home office."},
	{ID: 3, Name: "Train Switch", Price: 79.99, Image: "/img/products/rail_bill_exchange_train.jpg", Description: "Directional switch for train enthusiasts."},
	{ID: 4, Name: "Switchboard", Price: 49.99, Image: "/img/products/switchboard.jpg", Description: "Who needs a cellphone when you have a switchboard?"},
	{ID: 5, Name: "Light Switch 'Classic'", Price: 59.99, Image: "/img/products/rustic_switch.jpg", Description: "Probably won't burn your house down."},
	{ID: 6, Name: "Advanced Network Switch", Price: 249.99, Image: "/img/products/complex_network_switch.jpg", Description: "Can you figure out where these cables go? Neither can we."},
	{ID: 7, Name: "Red Switch", Price: 39.99, Image: "/img/products/red_switch.jpg", Description: "For those who like to live life on the edge."},
	{ID: 8, Name: "Industrial Switch", Price: 69.99, Image: "/img/products/industrial_switch.jpg", Description: "Turn on industry with this marvel of switching innovation."},
}

func buildDataMap() map[string]map[int]*Product {
	m := map[string]map[int]*Product{
		"products": {},
	}
	for _, p := range seedProducts {
		m["products"][p.ID] = p
	}
	return m
}

import React, { useState } from "react";
import { View, FlatList } from "react-native";
import { TextInput, Button, ActivityIndicator } from "react-native-paper";
import axios from "axios";
import UserCard from "../components/UserCard";

const API_BASE = process.env.EXPO_PUBLIC_API_BASE || "http://192.168.1.6:8080";

export default function SearchScreen() {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState([]);
  const [loading, setLoading] = useState(false);

  const handleSearch = async () => {
    if (!query.trim()) return;
    setLoading(true);
    try {
      const res = await axios.get(`${API_BASE}/api/search?q=${query}`);
      setResults(res.data.users);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  return (
    <View style={{ flex: 1, padding: 16 }}>
      <TextInput
        label="Search username"
        value={query}
        onChangeText={setQuery}
        mode="outlined"
      />
      <Button
        mode="contained"
        style={{ marginVertical: 8, backgroundColor: "#FFD700" }}
        onPress={handleSearch}
      >
        Search
      </Button>

      {loading ? (
        <ActivityIndicator size="large" style={{ marginTop: 20 }} />
      ) : (
        <FlatList
          data={results}
          keyExtractor={(item) => item.id}
          renderItem={({ item }) => (
            <UserCard
              rank={item.global_rank}
              username={item.username}
              rating={item.rating}
            />
          )}
        />
      )}
    </View>
  );
}

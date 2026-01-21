import React, { useState } from "react";
import { View, FlatList } from "react-native";
import {
  TextInput,
  Button,
  ActivityIndicator,
  Snackbar,
  Text,
  Appbar
} from "react-native-paper";
import axios from "axios";
import UserCard from "../components/UserCard";

const API_BASE = process.env.EXPO_PUBLIC_API_BASE || "http://192.168.1.6:8080";

export default function UpdateRatingScreen() {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState([]);
  const [selectedUser, setSelectedUser] = useState(null);
  const [rating, setRating] = useState("");
  const [loading, setLoading] = useState(false);
  const [updating, setUpdating] = useState(false);
  const [snackbar, setSnackbar] = useState({
    visible: false,
    message: "",
    success: false,
  });

  const showSnackbar = (message, success = false) => {
    setSnackbar({ visible: true, message, success });
  };
  const hideSnackbar = () => setSnackbar({ ...snackbar, visible: false });

  const searchUsers = async () => {
    if (!query.trim()) return;
    setLoading(true);
    try {
      const res = await axios.get(`${API_BASE}/api/search?q=${query}`);
      setResults(res.data.users || []);
      if ((res.data.users || []).length === 0) showSnackbar("No users found ❌");
    } catch (err) {
      console.error(err);
      showSnackbar("Error searching users ❌");
    } finally {
      setLoading(false);
    }
  };

  const handleUpdate = async () => {
    if (!selectedUser || !rating.trim()) {
      showSnackbar("Select a user and enter a rating ❗");
      return;
    }

    setUpdating(true);
    try {
      await axios.post(`${API_BASE}/api/user/${selectedUser.id}/rating`, {
        rating: parseInt(rating, 10),
      });
      showSnackbar("✅ Rating updated successfully!", true);
      setResults([]);
      setQuery("");
      setRating("");
      setSelectedUser(null);
    } catch (err) {
      console.error(err);
      showSnackbar(`❌ ${err.response?.data || err.message}`);
    } finally {
      setUpdating(false);
    }
  };

  return (
    <View style={{ flex: 1, backgroundColor: "#000" }}>
      <Appbar.Header style={{ backgroundColor: "#111" }}>
        <Appbar.Content title="Update Rating" color="#FFD700" style={{paddingHorizontal: 10}}/>
      </Appbar.Header>

      {/* 🔹 Search input */}
      <View style={{ paddingHorizontal: 16, paddingTop: 10 }}>
        <TextInput
          label="Search Username"
          mode="outlined"
          value={query}
          onChangeText={setQuery}
          onSubmitEditing={searchUsers}
          style={{
            marginBottom: 8,
            backgroundColor: "#1a1a1a",
          }}
          outlineColor="#FFD700"
          activeOutlineColor="#FFD700"
          textColor="#fff"
          placeholderTextColor="#888"
        />

        <Button
          mode="contained"
          onPress={searchUsers}
          loading={loading}
          disabled={loading}
          style={{
            marginBottom: 8,
            backgroundColor: "#FFD700",
          }}
          labelStyle={{ color: "#000", fontWeight: "bold" }}
        >
          Search
        </Button>
      </View>

      {/* 🔹 User search results */}
      {loading ? (
        <ActivityIndicator color="#FFD700" style={{ marginTop: 20 }} />
      ) : (
        <FlatList
          data={results}
          keyExtractor={(item) => item.id}
          renderItem={({ item }) => (
            <View style={{ marginHorizontal: 10 }}>
              <UserCard
                rank={item.global_rank}
                username={item.username}
                rating={item.rating}
                highlight={selectedUser?.id === item.id}
                onPress={() => setSelectedUser(item)}
              />
              
            </View>
          )}
        />
      )}

      {/* 🔹 Rating update input */}
      {selectedUser && (
        <View style={{ padding: 16, borderTopWidth: 1, borderTopColor: "#333" }}>
          <Text style={{ color: "#FFD700", marginBottom: 6, fontSize: 15 }}>
            Update Rating for {selectedUser.username}
          </Text>

          <TextInput
            label="New Rating (100–5000)"
            mode="outlined"
            value={rating}
            onChangeText={setRating}
            keyboardType="numeric"
            style={{
              marginBottom: 8,
              backgroundColor: "#1a1a1a",
            }}
            outlineColor="#FFD700"
            activeOutlineColor="#FFD700"
            textColor="#fff"
          />

          <Button
            mode="contained"
            onPress={handleUpdate}
            loading={updating}
            disabled={updating}
            style={{
              backgroundColor: "#FFD700",
              marginBottom: 10,
            }}
            labelStyle={{ color: "#000", fontWeight: "bold" }}
          >
            Update Rating
          </Button>
        </View>
      )}

      {/* 🔹 Snackbar notification */}
      <Snackbar
        visible={snackbar.visible}
        onDismiss={hideSnackbar}
        duration={2500}
        style={{
          backgroundColor: snackbar.success ? "#228B22" : "#B22222",
          borderRadius: 10,
        }}
      >
        <Text style={{ color: "#fff" }}>{snackbar.message}</Text>
      </Snackbar>
    </View>
  );
}

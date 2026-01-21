import React, { createContext, useContext, useState, useCallback } from "react";
import { Snackbar, Text } from "react-native-paper";

const SnackbarContext = createContext();

export const useSnackbar = () => useContext(SnackbarContext);

export const SnackbarProvider = ({ children }) => {
  const [visible, setVisible] = useState(false);
  const [message, setMessage] = useState("");
  const [success, setSuccess] = useState(false);

  const showSnackbar = useCallback((msg, ok = false) => {
    setMessage(msg);
    setSuccess(ok);
    setVisible(true);
  }, []);

  const hideSnackbar = () => setVisible(false);

  return (
    <SnackbarContext.Provider value={{ showSnackbar, hideSnackbar }}>
      {children}
      <Snackbar
        visible={visible}
        onDismiss={hideSnackbar}
        duration={2500}
        style={{
          backgroundColor: success ? "#228B22" : "#B22222",
          borderRadius: 10,
        }}
      >
        <Text style={{ color: "#fff" }}>{message}</Text>
      </Snackbar>
    </SnackbarContext.Provider>
  );
};

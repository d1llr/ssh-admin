import React from 'react';
import ReactDOM from 'react-dom';
import { useFormik } from 'formik';
import * as yup from 'yup';
import {Button, TextField} from "@mui/material";
import { Connect} from "../../wailsjs/go/ui/SSHService";


const validationSchema = yup.object({
    host: yup
        .string(),
    username: yup
        .string(),
    password: yup
        .string()
});

const AddSsh = () => {
    const formik = useFormik({
        initialValues: {
            host: '127.0.0.1',
            username: 'root',
            password: ''
        },
        validationSchema: validationSchema,
        onSubmit: async (values) => {
            alert(JSON.stringify(values, null, 2));
            try {
                await Connect(
                   values.host,
                    values.username,
                    values.password,
                );
            } catch (e) {
                console.error(e);
                // тут можно показать ошибку пользователю
            }
        },
    });

    return (
        <div>
            <form onSubmit={formik.handleSubmit} className="flex flex-col gap-3">
                <TextField
                    fullWidth
                    id="host"
                    name="host"
                    label="host"
                    value={formik.values.host}
                    onChange={formik.handleChange}
                    onBlur={formik.handleBlur}
                    error={formik.touched.host && Boolean(formik.errors.host)}
                    helperText={formik.touched.host && formik.errors.host}
                />
                <TextField
                    fullWidth
                    id="username"
                    name="username"
                    label="username"
                    value={formik.values.username}
                    onChange={formik.handleChange}
                    onBlur={formik.handleBlur}
                    error={formik.touched.username && Boolean(formik.errors.username)}
                    helperText={formik.touched.username && formik.errors.username}
                />
                <TextField
                    fullWidth
                    id="password"
                    name="password"
                    label="Password"
                    type="password"
                    value={formik.values.password}
                    onChange={formik.handleChange}
                    onBlur={formik.handleBlur}
                    error={formik.touched.password && Boolean(formik.errors.password)}
                    helperText={formik.touched.password && formik.errors.password}
                />
                <Button color="primary" variant="contained" fullWidth type="submit">
                    Connect
                </Button>
            </form>
        </div>
    );
};

export default AddSsh;